package testing

import (
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	"github.com/tnurhidayah24/golang-migration/app/rest/handler"
	testing "github.com/tnurhidayah24/golang-migration/app/rest/handler/testing"
	service "github.com/tnurhidayah24/golang-migration/app/service/testing"
	"gorm.io/gorm"
)

type Routes struct{ List handler.Endpoint }

func New(db *gorm.DB) Routes {
	h := testing.Handler{Service: service.New(repo.NewTestingRepository(db))}
	return Routes{List: handler.Endpoint{Status: 200, AllowQuery: true, Handle: h.List}}
}
