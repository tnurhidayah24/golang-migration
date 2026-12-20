package schema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	authSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/auth"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access, features modules) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"me":           middleware.Auth(authSchema.MeSchema()),
		"testing_page": middleware.Auth(features.Testing.Page()), // starter:example
		"view_testing": middleware.Auth(features.Testing.List()), // starter:example
		// generate:queries
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
