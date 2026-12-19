package testingRepo

import (
	"context"
	"database/sql"
	ref "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/testing"
	"github.com/tnurhidayah24/golang-migration/app/validation"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type testingRepository struct{ db *gorm.DB }
type TestingRepository interface {
	List(context.Context, validation.List, bool) ([]*model.TestingView, int64, error)
	Types(context.Context, []int) (map[int]*ref.TestingType, error)
}

func NewTestingRepository(db *gorm.DB) TestingRepository { return &testingRepository{db: db} }
func (r *testingRepository) List(ctx context.Context, q validation.List, count bool) ([]*model.TestingView, int64, error) {
	rows := []*model.TestingView{}
	var total int64
	load := func(tx *gorm.DB) error {
		db := tx.Table("testing.v_testing")
		if q.Search != "" {
			db = db.Where("strpos(lower(name),lower(?)) > 0", q.Search)
		}
		if q.TypeID > 0 {
			db = db.Where("testing_type_id = ?", q.TypeID)
		}
		if count {
			if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
				return err
			}
		}
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: q.Sort}, Desc: q.Order == "DESC"})
		if q.Sort != "id" {
			db = db.Order("id ASC")
		}
		return db.Offset((q.Page - 1) * q.Limit).Limit(q.Limit).Find(&rows).Error
	}
	db := r.db.WithContext(ctx)
	var err error
	if count {
		err = db.Transaction(load, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	} else {
		err = load(db)
	}
	return rows, total, err
}
func (r *testingRepository) Types(ctx context.Context, ids []int) (map[int]*ref.TestingType, error) {
	var rows []*ref.TestingType
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make(map[int]*ref.TestingType, len(rows))
	for _, v := range rows {
		result[v.ID] = v
	}
	return result, nil
}
