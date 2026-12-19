package seeder

import (
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"

	"gorm.io/gorm"
)

func SeedTestingType(db *gorm.DB) (int, error) {
	testingType := referencesModel.TestingType{Name: "Testing Hello"}
	err := db.Where("name = ?", testingType.Name).FirstOrCreate(&testingType).Error
	return testingType.ID, err
}
