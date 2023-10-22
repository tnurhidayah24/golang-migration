package seeder

import (
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"

	"gorm.io/gorm"
)

func SeedTestingType(db *gorm.DB) {
	testingType := []referencesModel.TestingType{
		{Name: "Testing Hello"},
	}

	for _, testingType := range testingType {
		db.Create(&testingType)
	}
}
