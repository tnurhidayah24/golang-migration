package referencesModel

import "gorm.io/gorm"

// Testing Type struct
type TestingType struct {
	gorm.Model
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"column:name"`
}

func (TestingType) TableName() string {
	return "reference.testing_types"
}
