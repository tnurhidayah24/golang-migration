package utils

import (
	"fmt"
	"os"

	tableMigration "github.com/tnurhidayah24/golang-migration/app/database/migration/table"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Get DB Connection
func ConnectDB() (*gorm.DB, error) {
	return GetConection()
}

func GetConection() (*gorm.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	pqlInfo := fmt.Sprintf("host=%v port=%v user=%v password=%v dbname=%v sslmode=disable",
		host, port, user, password, dbname)
	db, _ := gorm.Open(postgres.Open(pqlInfo), &gorm.Config{})

	tableMigration.DownTable(db)
	tableMigration.UpTable(db)
	return db, nil
}
