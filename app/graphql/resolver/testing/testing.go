package testingResolver

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	testingRepository "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"

	"github.com/graphql-go/graphql"
	"gorm.io/gorm"
)

type testingResolver struct {
	db                *gorm.DB
	testingRepository testingRepository.TestingRepository
}

type TestingResolver interface {
	GetTestingResolver(params graphql.ResolveParams) ([]*testingModel.TestingView, error)
}

func NewTestingResolver(
	_db *gorm.DB,
	_testingRepository testingRepository.TestingRepository,
) TestingResolver {
	return &testingResolver{
		db:                _db,
		testingRepository: _testingRepository,
	}
}

func (testingResolver *testingResolver) GetTestingResolver(params graphql.ResolveParams) ([]*testingModel.TestingView, error) {

	rawData, err := testingResolver.testingRepository.GetTestingRepo(params.Context)

	return rawData, err
}
