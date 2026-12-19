package testingRepo

import (
	"context"
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

type testingRepository struct {
	db *gorm.DB
}

type TestingRepository interface {
	GetTestingRepo(context.Context, int) ([]*testingModel.TestingView, error)
}

func NewTestingRepository(db *gorm.DB) TestingRepository {
	return &testingRepository{
		db: db,
	}
}

func (testingRepo *testingRepository) GetTestingRepo(ctx context.Context, limit int) ([]*testingModel.TestingView, error) {
	result := []*testingModel.TestingView{}
	err := testingRepo.db.WithContext(ctx).Table("testing.v_testing").Order("id").Limit(limit).Find(&result).Error
	return result, err
}
