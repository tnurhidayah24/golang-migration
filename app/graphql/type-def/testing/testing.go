package testingTypeDef

import (
	"github.com/graphql-go/graphql"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	"github.com/tnurhidayah24/golang-migration/app/graphql/dataloader"
	page "github.com/tnurhidayah24/golang-migration/app/graphql/pagination"
)

var testingType = graphql.NewObject(graphql.ObjectConfig{Name: "TestingType", Fields: graphql.Fields{
	"id": {Type: graphql.Int}, "name": {Type: graphql.String},
}})
var Testing = graphql.NewObject(graphql.ObjectConfig{Name: "testing", Fields: graphql.Fields{
	"id": {Type: graphql.Int}, "name": {Type: graphql.String},
	"testing_type_id": {Type: graphql.Int}, "testing_type_name": {Type: graphql.String},
	"testing_type": {Type: testingType, Resolve: func(p graphql.ResolveParams) (any, error) {
		return dataloader.LoadType(p.Context, p.Source.(*model.TestingView).Testing_Type_ID), nil
	}},
}})
var pagination = graphql.NewObject(graphql.ObjectConfig{Name: "Pagination", Fields: graphql.Fields{
	"current_page": {Type: graphql.Int}, "limit": {Type: graphql.Int}, "total_page": {Type: graphql.Int}, "total_data": {Type: graphql.Int},
}})
var Page = graphql.NewObject(graphql.ObjectConfig{Name: "TestingPage", Fields: graphql.Fields{
	"data": {Type: graphql.NewList(Testing)}, "pagination": {Type: pagination},
}})
var sortOrder = graphql.NewEnum(graphql.EnumConfig{Name: "SortOrder", Values: graphql.EnumValueConfigMap{"ASC": {Value: "ASC"}, "DESC": {Value: "DESC"}}})

func ListArgs(limit int) graphql.FieldConfigArgument {
	args := page.Arguments(limit)
	args["sort_order"] = &graphql.ArgumentConfig{Type: sortOrder, DefaultValue: "ASC"}
	args["testing_type_id"] = &graphql.ArgumentConfig{Type: graphql.Int}
	return args
}
