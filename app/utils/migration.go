package utils

import (
	"gorm.io/gorm"
)

func CreateSchemas(db *gorm.DB, schemas ...string) error {
	for _, schema := range schemas {
		query := "CREATE SCHEMA IF NOT EXISTS " + schema + ";"
		if err := db.Exec(query).Error; err != nil {
			return err
		}
	}
	return nil
}
