package tableMigration

import (
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func DownTable(db *gorm.DB) error {
	// Down tables
	db.Migrator().DropTable(
		&testingModel.Testing{},
		&referencesModel.TestingType{},
	)
	return nil
}
