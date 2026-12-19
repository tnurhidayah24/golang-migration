package tableMigration

import (
	auth "github.com/tnurhidayah24/golang-migration/app/database/models/auth"
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func UpTable(db *gorm.DB) error {
	// Up tables
	return db.AutoMigrate(
		&auth.User{}, &auth.Session{}, &auth.RefreshToken{},
		&testingModel.Testing{},
		&referencesModel.TestingType{},
	)
}
