package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/tnurhidayah24/golang-migration/app/config"
	middleware "github.com/tnurhidayah24/golang-migration/app/context"
	authRoutes "github.com/tnurhidayah24/golang-migration/app/rest/routes/auth"
	auth "github.com/tnurhidayah24/golang-migration/app/service/auth"
	// starter:begin
	testingRoutes "github.com/tnurhidayah24/golang-migration/app/rest/routes/testing"
	// starter:end
	// generate:imports
)

func Register(router *gin.Engine, db *gorm.DB, sessions *auth.Service, guard *middleware.Guard, cfg config.API) {
	access := policies{guard: guard, timeout: cfg.QueryTimeout}
	v1 := router.Group("/api/v1")
	authAPI := authRoutes.New(sessions)
	v1.POST("/auth/login", access.Public(authAPI.Login))
	v1.POST("/auth/refresh", access.Public(authAPI.Refresh))
	v1.GET("/auth/me", access.Auth(authAPI.Me))
	v1.POST("/auth/logout", access.Auth(authAPI.Logout))
	// starter:begin
	testingAPI := testingRoutes.New(db)
	v1.GET("/testing", access.Auth(testingAPI.List))
	// starter:end
	// generate:routes
}
