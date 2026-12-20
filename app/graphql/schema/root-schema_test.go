package schema

import (
	"context"
	"testing"

	"github.com/tnurhidayah24/golang-migration/app/graphql/dataloader"
)

func TestPrepareCtxIsolatesLoaders(t *testing.T) {
	_, _, prepare, err := InitGraphQLSchema(nil)
	if err != nil {
		t.Fatal(err)
	}
	parent := context.Background()
	first, second := prepare(parent), prepare(parent)
	// Queue a lookup without executing it. The second request must have no pending IDs.
	dataloader.LoadType(first, 1)
	if row, err := dataloader.LoadType(second, 0)(); err != nil || row != nil {
		t.Fatalf("unexpected lookup in second request: %v, %v", row, err)
	}
}
