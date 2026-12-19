package schema

import (
	"log"

	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/golang-migration/app/context"
)

// initial graphql schema
func InitGraphQLSchema() (graphql.Schema, context.Policies) {
	middleware := context.NewAccess()
	rootQuery := initRootQuery(middleware)
	rootMutation := initRootMutation(middleware)

	schemaConfig := graphql.SchemaConfig{
		Query:    graphql.NewObject(rootQuery),
		Mutation: graphql.NewObject(rootMutation),
	}
	schema, err := graphql.NewSchema(schemaConfig)
	if err != nil {
		log.Fatalf("failed to create new schema: %v", err)
	}
	return schema, middleware.Policies(rootQuery, rootMutation)
}
