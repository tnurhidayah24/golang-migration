package testingSchema

import (
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	testingTypeDef "github.com/tnurhidayah24/golang-migration/app/graphql/type-def/testing"

	"github.com/graphql-go/graphql"
)

func ViewTestingSchema(r testingResolver.TestingResolver) *graphql.Field {
	return &graphql.Field{Type: graphql.NewList(testingTypeDef.Testing), Description: "Daftar testing", Args: testingTypeDef.ListArgs(100), Resolve: resolveList(r, false)}
}
func TestingPageSchema(r testingResolver.TestingResolver) *graphql.Field {
	return &graphql.Field{Type: testingTypeDef.Page, Description: "Daftar testing dan informasi halaman", Args: testingTypeDef.ListArgs(10), Resolve: resolveList(r, true)}
}
func resolveList(r testingResolver.TestingResolver, paged bool) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		return r.Resolve(p, paged)
	}
}
