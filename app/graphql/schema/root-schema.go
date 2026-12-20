package schema

import (
	"context"

	"github.com/graphql-go/graphql"
	appcontext "github.com/tnurhidayah24/golang-migration/app/context"
	testingSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/testing"
	"gorm.io/gorm"
	// generate:imports
)

type modules struct {
	Testing *testingSchema.Fields
	// generate:modules
}

func InitGraphQLSchema(db *gorm.DB) (graphql.Schema, appcontext.Policies, func(context.Context) context.Context, error) {
	features := modules{
		Testing: testingSchema.New(db),
		// generate:wire
	}
	prepareCtx := func(ctx context.Context) context.Context {
		return features.Testing.WithLoader(ctx)
	}
	middleware := appcontext.NewAccess()
	rootQuery := initRootQuery(middleware, features)
	rootMutation := initRootMutation(middleware, features)

	schemaConfig := graphql.SchemaConfig{
		Query:    graphql.NewObject(rootQuery),
		Mutation: graphql.NewObject(rootMutation),
	}
	schema, err := graphql.NewSchema(schemaConfig)
	return schema, middleware.Policies(rootQuery, rootMutation), prepareCtx, err
}
