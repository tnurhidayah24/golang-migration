package testingTypeDef

import (
	"github.com/graphql-go/graphql"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	"github.com/tnurhidayah24/golang-migration/app/graphql/dataloader"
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
	return graphql.FieldConfigArgument{
		"page": {Type: graphql.Int, DefaultValue: 1}, "limit": {Type: graphql.Int, DefaultValue: limit},
		"sort_by": {Type: graphql.String, DefaultValue: "id"}, "sort_order": {Type: sortOrder, DefaultValue: "ASC"},
		"search": {Type: graphql.String}, "testing_type_id": {Type: graphql.Int},
	}
}
