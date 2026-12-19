package app

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/tnurhidayah24/golang-migration/app/config"
	"github.com/tnurhidayah24/golang-migration/app/context"
	viewsMigration "github.com/tnurhidayah24/golang-migration/app/database/migration/view"
	authRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	testingRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	"github.com/tnurhidayah24/golang-migration/app/database/seeder"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	auth "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/auth"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	"github.com/tnurhidayah24/golang-migration/app/graphql/schema"
	authService "github.com/tnurhidayah24/golang-migration/app/service/auth"
	testingService "github.com/tnurhidayah24/golang-migration/app/service/testing"
	"github.com/tnurhidayah24/golang-migration/app/utils"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
)

type App struct{ server *http.Server }

func New(cfg config.Config) (*App, error) {
	db, err := utils.ConnectDB(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("database initialization: %w", err)
	}
	if err := viewsMigration.ViewsMigration(db); err != nil {
		return nil, fmt.Errorf("view migration: %w", err)
	}
	if cfg.API.Development {
		if err := seeder.Seed(db); err != nil {
			return nil, fmt.Errorf("development seed: %w", err)
		}
	}
	sessions := authService.New(authRepo.New(db), cfg.Auth)
	resolver := testingResolver.NewTestingResolver(testingService.New(testingRepo.NewTestingRepository(db)))
	gqlSchema, policies, err := schema.InitGraphQLSchema()
	if err != nil {
		return nil, fmt.Errorf("GraphQL schema: %w", err)
	}
	api := context.GraphQL(gqlSchema, policies, resolver, auth.New(sessions), sessions, cfg.API)
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(gin.CustomRecovery(func(c *gin.Context, _ any) { c.Abort(); exception.Write(c.Writer, exception.ErrInternal) }))
	router.POST("/", gin.WrapH(api))
	if cfg.API.Development {
		playground := handler.New(&handler.Config{Schema: &gqlSchema, Playground: true})
		router.GET("/", func(c *gin.Context) {
			// The library executes URL queries before rendering Playground.
			if c.Request.URL.RawQuery != "" {
				exception.Write(c.Writer, exception.ErrValidation)
				return
			}
			c.Request.Header.Set("Accept", "text/html")
			c.Header("Cache-Control", "no-store")
			c.Header("Content-Security-Policy", "upgrade-insecure-requests; default-src 'none'; script-src 'unsafe-inline' https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/js/middleware.js; style-src 'unsafe-inline' https://cdn.jsdelivr.net https://fonts.googleapis.com; font-src data: https://fonts.gstatic.com https://cdn.jsdelivr.net; img-src data: https://cdn.jsdelivr.net; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			c.Header("Referrer-Policy", "no-referrer")
			playground.ServeHTTP(c.Writer, c.Request)
		})
	}
	server := &http.Server{Addr: cfg.API.Address, Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: cfg.API.QueryTimeout + 15*time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	return &App{server: server}, nil
}
func (a *App) Run() error {
	log.Println("GraphQL listening on", a.server.Addr)
	return a.server.ListenAndServe()
}
