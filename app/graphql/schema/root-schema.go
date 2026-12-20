package schema

import (
	"context"

	"github.com/graphql-go/graphql"
	appcontext "github.com/tnurhidayah24/golang-migration/app/context"
	testingRepo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	testingService "github.com/tnurhidayah24/golang-migration/app/service/testing"
	"gorm.io/gorm"
	// generate:imports
)

type modules struct {
	testing testingResolver.TestingResolver
	// generate:modules
}

func InitGraphQLSchema(db *gorm.DB) (graphql.Schema, appcontext.Policies, func(context.Context) context.Context, error) {
	repo := testingRepo.NewTestingRepository(db)
	features := modules{
		testing: testingResolver.NewTestingResolver(testingService.New(repo)),
		// generate:wire
	}
	prepareCtx := func(ctx context.Context) context.Context {
		return features.testing.WithLoader(ctx)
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
