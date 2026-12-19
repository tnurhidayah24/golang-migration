package seeder

import "gorm.io/gorm"

func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		typeID, err := SeedTestingType(tx)
		if err != nil {
			return err
		}
		return SeedTesting(tx, typeID)
	})
}
