package testing

import (
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
)

type Item struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	TypeID   int    `json:"testing_type_id"`
	TypeName string `json:"testing_type_name"`
}

func Items(rows []*model.TestingView) []Item {
	items := make([]Item, len(rows))
	for i, row := range rows {
		items[i] = Item{ID: row.ID, Name: row.Name, TypeID: row.Testing_Type_ID, TypeName: row.Testing_Type_Name}
	}
	return items
}
