package schema

import (
	testingSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/testing"

	"github.com/graphql-go/graphql"
)

func initRootQuery() graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"view_testing": testingSchema.ViewTestingSchema(),
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
