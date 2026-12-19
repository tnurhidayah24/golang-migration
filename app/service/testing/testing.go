package testing

import (
	"context"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
)

type Service struct{ repo repo.TestingRepository }

func New(r repo.TestingRepository) *Service { return &Service{repo: r} }
func (s *Service) List(ctx context.Context) ([]*model.TestingView, error) {
	const maxRows = 100
	return s.repo.GetTestingRepo(ctx, maxRows)
}
