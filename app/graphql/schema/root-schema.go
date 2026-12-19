package schema

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/golang-migration/app/context"
)

// initial graphql schema
func InitGraphQLSchema() (graphql.Schema, context.Policies, error) {
	middleware := context.NewAccess()
	rootQuery := initRootQuery(middleware)
	rootMutation := initRootMutation(middleware)

	schemaConfig := graphql.SchemaConfig{
		Query:    graphql.NewObject(rootQuery),
		Mutation: graphql.NewObject(rootMutation),
	}
	schema, err := graphql.NewSchema(schemaConfig)
	return schema, middleware.Policies(rootQuery, rootMutation), err
}
