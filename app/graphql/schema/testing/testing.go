package testingSchema

import (
	"context"

	"github.com/graphql-go/graphql"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	resolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
	types "github.com/tnurhidayah24/golang-migration/app/graphql/type-def/testing"
	service "github.com/tnurhidayah24/golang-migration/app/service/testing"
	"gorm.io/gorm"
)

type Fields struct {
	r resolver.TestingResolver
}

func New(db *gorm.DB) *Fields {
	svc := service.New(repo.NewTestingRepository(db))
	return &Fields{r: resolver.NewTestingResolver(svc)}
}

func (f *Fields) WithLoader(ctx context.Context) context.Context {
	return f.r.WithLoader(ctx)
}

func (f *Fields) List() *graphql.Field {
	return &graphql.Field{
		Type:        graphql.NewList(types.Testing),
		Description: "Daftar testing",
		Args:        types.ListArgs(100),
		Resolve:     f.resolveList(false),
	}
}

func (f *Fields) Page() *graphql.Field {
	return &graphql.Field{
		Type:        types.Page,
		Description: "Daftar testing dan informasi halaman",
		Args:        types.ListArgs(10),
		Resolve:     f.resolveList(true),
	}
}

func (f *Fields) resolveList(paged bool) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		return f.r.Resolve(p, paged)
	}
}
