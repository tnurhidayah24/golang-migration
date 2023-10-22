package testingModel

import (
	referencesModel "github.com/tnurhidayah24/golang-migration/app/database/models/references"

	"gorm.io/gorm"
)

// Testing struct
type Testing struct {
	gorm.Model
	ID              int                         `gorm:"primaryKey;autoIncrement"`
	Name            string                      `gorm:"column:name"`
	TestingType     referencesModel.TestingType `gorm:"foreignKey:testing_type_id"`
	Testing_Type_ID int                         `gorm:"column:testing_type_id;foreignKey:testing_type_id;references:reference.testing_types(ID);constraint:testing_type_id"`
}

// for v_testing condition
type TestingView struct {
	ID                int
	Name              string
	Testing_Type_ID   int
	Testing_Type_Name string
}

func (Testing) TableName() string {
	return "testing.testings"
}
