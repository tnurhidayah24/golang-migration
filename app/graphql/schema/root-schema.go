package schema

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/golang-migration/app/context"
	"gorm.io/gorm"
	// generate:imports
)

type modules struct {
	// generate:modules
}

// initial graphql schema
func InitGraphQLSchema(db *gorm.DB) (graphql.Schema, context.Policies, error) {
	features := modules{
		// generate:wire
	}
	middleware := context.NewAccess()
	rootQuery := initRootQuery(middleware, features)
	rootMutation := initRootMutation(middleware, features)

	schemaConfig := graphql.SchemaConfig{
		Query:    graphql.NewObject(rootQuery),
		Mutation: graphql.NewObject(rootMutation),
	}
	schema, err := graphql.NewSchema(schemaConfig)
	return schema, middleware.Policies(rootQuery, rootMutation), err
}
