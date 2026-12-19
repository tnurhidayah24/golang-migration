package utils

import (
	"github.com/tnurhidayah24/golang-migration/app/config"

	tableMigration "github.com/tnurhidayah24/golang-migration/app/database/migration/table"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(cfg config.Database) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := CreateSchemas(db, "testing", "reference", "auth"); err != nil {
		return nil, err
	}
	if err := tableMigration.UpTable(db); err != nil {
		return nil, err
	}
	return db, nil
}
