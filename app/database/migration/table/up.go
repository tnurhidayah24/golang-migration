package tableMigration

import (
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func UpTable(db *gorm.DB) error {
	// Up tables
	db.AutoMigrate(
		&testingModel.Testing{},
		&referencesModel.TestingType{},
	)

	return nil
}
