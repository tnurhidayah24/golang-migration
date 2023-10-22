package viewsMigration

import (
	"gorm.io/gorm"
)

type viewMigration func()

func ViewsMigration(db *gorm.DB) {
	newViewMigration := []viewMigration{
		func() {
			NewTestingView(db)
			// other views
			// ....
		},
	}

	for _, fn := range newViewMigration {
		fn()
	}
}
