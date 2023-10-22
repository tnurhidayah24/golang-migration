package viewsMigration

import (
	testingModel "github.com/tnurhidayah24/golang-migration/app/database/models/testing"

	"gorm.io/gorm"
)

func NewTestingView(db *gorm.DB) error {
	tableName := "testing.v_testing"
	query := db.Model(testingModel.Testing{}).Select(
		`
			testings.id, 
			testings.name,
			testings.created_at,
			testings.updated_at,
			testings.deleted_at,
			testing_types.id AS testing_type_id,
			testing_types.name AS testing_type_name
		`).Joins(`
			LEFT JOIN reference.testing_types ON testings.testing_type_id = testing_types.id
		`)

	//droping view if exist
	db.Migrator().DropView(tableName)

	// creating view
	db.Migrator().CreateView(tableName, gorm.ViewOption{
		Query:   query,
		Replace: true,
	})

	return nil
}
