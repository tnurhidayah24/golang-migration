package seeder

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func SeedTesting(db *gorm.DB, typeID int) error {
	testing := testingModel.Testing{Name: "Testing 1", Testing_Type_ID: typeID}
	return db.Where("name = ? AND testing_type_id = ?", testing.Name, typeID).FirstOrCreate(&testing).Error
}
