package testingSchema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	testingTypeDef "github.com/tnurhidayah24/golang-migration/app/graphql/type-def/testing"

	"github.com/graphql-go/graphql"
)

func ViewTestingSchema() *graphql.Field {
	return &graphql.Field{Type: graphql.NewList(testingTypeDef.Testing), Description: "Daftar testing", Args: testingTypeDef.ListArgs(100), Resolve: resolveList(false)}
}
func TestingPageSchema() *graphql.Field {
	return &graphql.Field{Type: testingTypeDef.Page, Description: "Daftar testing dan informasi halaman", Args: testingTypeDef.ListArgs(10), Resolve: resolveList(true)}
}
func resolveList(paged bool) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		return p.Context.Value(context.TestingResolverKey).(testingResolver.TestingResolver).Resolve(p, paged)
	}
}
