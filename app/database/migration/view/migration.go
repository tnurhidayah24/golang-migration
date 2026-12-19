package viewsMigration

import (
	"gorm.io/gorm"
)

func ViewsMigration(db *gorm.DB) error {
	return NewTestingView(db)
}
