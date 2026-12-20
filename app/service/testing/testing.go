package testing

import (
	"context"
	ref "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/testing"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

type Service struct{ repo repo.TestingRepository }

func New(r repo.TestingRepository) *Service { return &Service{repo: r} }

type Page struct {
	Data         []*model.TestingView
	Total, Pages int64
}

func (s *Service) List(ctx context.Context, q validation.List, count bool) (Page, error) {
	if err := q.Validate("testing_type_id"); err != nil {
		return Page{}, err
	}
	rows, total, err := s.repo.List(ctx, q, count)
	limit := int64(q.Limit)
	return Page{Data: rows, Total: total, Pages: (total + limit - 1) / limit}, err
}
func (s *Service) Types(ctx context.Context, ids []int) (map[int]*ref.TestingType, error) {
	return s.repo.Types(ctx, ids)
}
