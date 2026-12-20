package schema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	testingSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/testing"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access, features modules) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"testing_page": middleware.Auth(testingSchema.TestingPageSchema(features.testing)),
		"view_testing": middleware.Auth(testingSchema.ViewTestingSchema(features.testing)),
		// generate:queries
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
