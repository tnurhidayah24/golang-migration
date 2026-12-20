package seeder

import "gorm.io/gorm"

func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// starter:begin
		typeID, err := SeedTestingType(tx)
		if err != nil {
			return err
		}
		if err := SeedTesting(tx, typeID); err != nil {
			return err
		}
		// starter:end
		// generate:seed
		return nil
	})
}
