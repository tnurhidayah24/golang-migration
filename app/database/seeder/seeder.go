package seeder

import "gorm.io/gorm"

/*
	Prioritize relations that have foreign keys
*/

type seeder func()

func Seed(db *gorm.DB) {
	newSeeder := []seeder{
		func() {
			// reference
			SeedTestingType(db)

			// testing
			SeedTeting(db)
			// other seeder
			// ....
		},
	}

	for _, fn := range newSeeder {
		fn()
	}
}
