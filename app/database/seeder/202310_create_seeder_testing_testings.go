package seeder

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func SeedTeting(db *gorm.DB) {
	testing := []testingModel.Testing{
		{Name: "Testing 1", Testing_Type_ID: 1},
	}

	for _, testing := range testing {
		db.Create(&testing)
	}
}
