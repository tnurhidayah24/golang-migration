package schema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	testingSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/testing"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"testing_page": middleware.Auth(testingSchema.TestingPageSchema()),
		"view_testing": middleware.Auth(testingSchema.ViewTestingSchema()),
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
