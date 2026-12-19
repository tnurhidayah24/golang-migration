package testingResolver

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	service "github.com/tnurhidayah24/golang-migration/app/service/testing"

	"github.com/graphql-go/graphql"
)

type testingResolver struct{ service *service.Service }

type TestingResolver interface {
	GetTestingResolver(params graphql.ResolveParams) ([]*testingModel.TestingView, error)
}

func NewTestingResolver(s *service.Service) TestingResolver { return &testingResolver{service: s} }

func (r *testingResolver) GetTestingResolver(params graphql.ResolveParams) ([]*testingModel.TestingView, error) {
	return r.service.List(params.Context)
}
