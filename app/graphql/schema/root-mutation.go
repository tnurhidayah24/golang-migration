package schema

import (
	"github.com/tnurhidayah24/golang-migration/app/context"
	authSchema "github.com/tnurhidayah24/golang-migration/app/graphql/schema/auth"

	"github.com/graphql-go/graphql"
)

func initRootMutation(middleware *context.Access) graphql.ObjectConfig {
	mutationFields := graphql.Fields{
		"login":        middleware.Public(authSchema.LoginSchema()),
		"refreshToken": middleware.Public(authSchema.RefreshTokenSchema()),
		"logout":       middleware.Auth(authSchema.LogoutSchema()),
	}
	return graphql.ObjectConfig{
		Name:   "Mutation",
		Fields: mutationFields,
	}
}
