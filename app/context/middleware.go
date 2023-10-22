package context

import (
	"context"
	"net/http"

	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"

	"github.com/gin-gonic/gin"
)

// UseCaseContext...
type UseCaseContext int
type contextKey string

const (
	// UseCaseContextKey ...
	ConfigKey          UseCaseContext = 0
	TestingResolverKey UseCaseContext = 1
)

const headersKey contextKey = "headers"

// ApplyContextMiddleware
func ApplyContextMiddleware(
	next http.Handler,
	TestingResolver testingResolver.TestingResolver,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization, token")

			auth := r.Header.Get("Authorization")
			ret := make(map[string]interface{})
			ret["auth"] = auth

			ctx := context.WithValue(r.Context(), headersKey, ret)

			ctx = context.WithValue(ctx, TestingResolverKey, TestingResolver)

			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

// ApplyAuthenticationMiddleware ...
func ApplyAuthenticationMiddleware(next http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		next.ServeHTTP(c.Writer, c.Request)
	}
}
