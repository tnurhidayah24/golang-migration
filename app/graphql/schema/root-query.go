package schema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access, features modules) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"testing_page": middleware.Auth(features.Testing.Page()),
		"view_testing": middleware.Auth(features.Testing.List()),
		// generate:queries
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
