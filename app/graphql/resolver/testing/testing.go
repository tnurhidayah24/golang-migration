package testingResolver

import (
	"context"
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	"github.com/tnurhidayah24/golang-migration/app/graphql/dataloader"
	service "github.com/tnurhidayah24/golang-migration/app/service/testing"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

type testingResolver struct{ service *service.Service }
type TestingResolver interface {
	Resolve(graphql.ResolveParams, bool) (any, error)
	WithLoader(context.Context) context.Context
}

func NewTestingResolver(s *service.Service) TestingResolver { return &testingResolver{service: s} }
func (r *testingResolver) WithLoader(ctx context.Context) context.Context {
	return dataloader.WithTypes(ctx, r.service.Types)
}
func (r *testingResolver) Resolve(p graphql.ResolveParams, paged bool) (any, error) {
	q := validation.List{}
	q.Page, _ = p.Args["page"].(int)
	q.Limit, _ = p.Args["limit"].(int)
	q.Search, _ = p.Args["search"].(string)
	q.Sort, _ = p.Args["sort_by"].(string)
	q.Order, _ = p.Args["sort_order"].(string)
	if v, ok := p.Args["testing_type_id"].(int); ok {
		if v <= 0 {
			return nil, exception.ErrValidation
		}
		q.TypeID = v
	}
	page, err := r.service.List(p.Context, q, paged)
	if err != nil {
		return nil, err
	}
	if !paged {
		return page.Data, nil
	}
	return map[string]any{"data": page.Data, "pagination": map[string]any{
		"current_page": q.Page, "limit": q.Limit, "total_page": page.Pages, "total_data": page.Total,
	}}, nil
}
