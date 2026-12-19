package app

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/tnurhidayah24/golang-migration/app/context"
	viewsMigration "github.com/tnurhidayah24/golang-migration/app/database/migration/view"
	testingRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	"github.com/tnurhidayah24/golang-migration/app/database/seeder"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	"github.com/tnurhidayah24/golang-migration/app/graphql/schema"
	"github.com/tnurhidayah24/golang-migration/app/utils"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
)

// App Struct
type App struct{}

// Initialize function
func (a *App) Initialize() {
	fmt.Println("testing database...")

	db, err := utils.ConnectDB()
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}

	if db != nil {
		fmt.Println("database connected")
		viewsMigration.ViewsMigration(db)
		seeder.Seed(db)

		// testing
		testingRepository := testingRepo.NewTestingRepository(db)
		testingResolver := testingResolver.NewTestingResolver(db, testingRepository)

		graphqlSchema := schema.InitGraphQLSchema()
		gqlHandler := context.ApplyContextMiddleware(
			handler.New(&handler.Config{
				Schema:     &graphqlSchema,
				Pretty:     true,
				Playground: true,
			}),

			testingResolver,
		)

		appHandler := context.ApplyAuthenticationMiddleware(gqlHandler)
		server := gin.Default()

		server.GET("/", appHandler)
		server.POST("/", appHandler)
		server.OPTIONS("/", appHandler)
		log.Fatal(server.Run(":" + os.Getenv("ACTIVE_PORT")))
	}
}

// Run Function
func (a *App) Run() {
	port := ":" + os.Getenv("ACTIVE_PORT")
	fmt.Println("GQL SERVICE RUN AT", port)
	fmt.Println(http.ListenAndServe(port, nil))
}
