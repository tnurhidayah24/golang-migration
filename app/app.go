package app

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/tnurhidayah24/golang-migration/app/context"
	viewsMigration "github.com/tnurhidayah24/golang-migration/app/database/migration/view"
	authRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	testingRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	"github.com/tnurhidayah24/golang-migration/app/database/seeder"
	auth "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/auth"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	"github.com/tnurhidayah24/golang-migration/app/graphql/schema"
	"github.com/tnurhidayah24/golang-migration/app/utils"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
)

type App struct{ server *http.Server }

func (a *App) Initialize() {
	env := os.Getenv("APP_ENV")
	if env != "" && env != "production" && env != "development" {
		log.Fatal("APP_ENV must be development or production")
	}
	development := env == "development"
	db, err := utils.ConnectDB()
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}
	authResolver, err := auth.New(authRepo.New(db), os.Getenv("JWT_SECRET"))
	if err != nil {
		log.Fatal(err)
	}
	viewsMigration.ViewsMigration(db)
	if development {
		if err := seeder.Seed(db); err != nil {
			log.Fatalf("development seed failed: %v", err)
		}
	}
	resolver := testingResolver.NewTestingResolver(db, testingRepo.NewTestingRepository(db))
	gqlSchema, policies := schema.InitGraphQLSchema()
	api := context.GraphQL(gqlSchema, policies, resolver, authResolver, development)

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(gin.Recovery())
	router.POST("/", gin.WrapH(api))
	if development {
		playground := handler.New(&handler.Config{Schema: &gqlSchema, Playground: true})
		router.GET("/", func(c *gin.Context) {
			// The library executes URL queries before rendering Playground.
			if c.Request.URL.RawQuery != "" {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}
			c.Request.Header.Set("Accept", "text/html")
			c.Header("Cache-Control", "no-store")
			c.Header("Content-Security-Policy", "upgrade-insecure-requests; default-src 'none'; script-src 'unsafe-inline' https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/js/middleware.js; style-src 'unsafe-inline' https://cdn.jsdelivr.net https://fonts.googleapis.com; font-src data: https://fonts.gstatic.com https://cdn.jsdelivr.net; img-src data: https://cdn.jsdelivr.net; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			c.Header("Referrer-Policy", "no-referrer")
			playground.ServeHTTP(c.Writer, c.Request)
		})
	}
	host := "127.0.0.1"
	if os.Getenv("BIND_HOST") != "" {
		host = os.Getenv("BIND_HOST")
	}
	a.server = &http.Server{Addr: host + ":" + os.Getenv("ACTIVE_PORT"), Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
}

func (a *App) Run() {
	log.Println("GraphQL listening on", a.server.Addr)
	log.Fatal(a.server.ListenAndServe())
}
