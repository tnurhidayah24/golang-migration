package testingSchema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	testingTypeDef "github.com/tnurhidayah24/golang-migration/app/graphql/type-def/testing"

	"github.com/graphql-go/graphql"
)

func ViewTestingSchema() *graphql.Field {
	return &graphql.Field{
		Type:        testingTypeDef.GetTestingList("testing"),
		Description: "Mengambil data di schema testing",
		Resolve: func(params graphql.ResolveParams) (interface{}, error) {
			DefineTestingResolver := params.Context.Value(context.TestingResolverKey).(testingResolver.TestingResolver)
			return DefineTestingResolver.GetTestingResolver(params)
		},
	}
}
