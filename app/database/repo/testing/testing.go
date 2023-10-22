package testingRepo

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

type testingRepository struct {
	db *gorm.DB
}

type TestingRepository interface {
	GetTestingRepo() ([]*testingModel.TestingView, error)
}

func NewTestingRepository(db *gorm.DB) TestingRepository {
	return &testingRepository{
		db: db,
	}
}

func (testingRepo *testingRepository) GetTestingRepo() ([]*testingModel.TestingView, error) {
	result := []*testingModel.TestingView{}
	schemaName := "testing"
	tableName := "v_testing"
	if err := testingRepo.db.Table(schemaName + "." + tableName).Find(&result).Error; err != nil {
		testingRepo.db.Table(schemaName + "." + tableName).Find(&result)
	}
	return result, nil
}
