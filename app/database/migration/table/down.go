package tableMigration

import (
	auth "github.com/tnurhidayah24/golang-migration/app/database/models/auth"
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func DownTable(db *gorm.DB) error {
	// Down tables
	return db.Migrator().DropTable(
		&auth.RefreshToken{}, &auth.Session{}, &auth.User{},
		&testingModel.Testing{},
		&referencesModel.TestingType{},
	)
}
