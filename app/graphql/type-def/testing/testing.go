package testingTypeDef

import "github.com/graphql-go/graphql"

func GetTesting(name string) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: name,
		Fields: graphql.Fields{
			"id":                &graphql.Field{Type: graphql.Int},
			"name":              &graphql.Field{Type: graphql.String},
			"testing_type_id":   &graphql.Field{Type: graphql.Int},
			"testing_type_name": &graphql.Field{Type: graphql.String},
		},
	})
}

func GetTestingList(name string) *graphql.List {
	return graphql.NewList(GetTesting(name))
}
