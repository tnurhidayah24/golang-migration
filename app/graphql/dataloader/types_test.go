package dataloader

import (
	"context"
	ref "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	"testing"
)

func TestBatchAndIsolation(t *testing.T) {
	calls := 0
	fetch := func(_ context.Context, ids []int) (map[int]*ref.TestingType, error) {
		calls++
		if len(ids) != 2 || ids[0] != 4 || ids[1] != 8 {
			t.Fatalf("unexpected batch %v", ids)
		}
		return map[int]*ref.TestingType{4: {ID: 4}}, nil
	}
	for i := 1; i <= 2; i++ {
		ctx := WithTypes(context.Background(), fetch)
		a, b, c := LoadType(ctx, 4), LoadType(ctx, 8), LoadType(ctx, 4)
		first, _ := a()
		missing, _ := b()
		again, _ := c()
		if calls != i || first == nil || missing != nil || first != again {
			t.Fatal("invalid cache or batching")
		}
	}
}
