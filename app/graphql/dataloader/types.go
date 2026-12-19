package dataloader

import (
	"context"
	ref "github.com/tnurhidayah24/golang-migration/app/database/models/references"
	"sync"
)

type batch func(context.Context, []int) (map[int]*ref.TestingType, error)
type loaderKey struct{}
type loader struct {
	mu      sync.Mutex
	fetch   batch
	pending []int
	cache   map[int]*ref.TestingType
	err     error
}

func WithTypes(ctx context.Context, fetch batch) context.Context {
	return context.WithValue(ctx, loaderKey{}, &loader{fetch: fetch, cache: make(map[int]*ref.TestingType)})
}

// graphql-go resolves list fields before executing the deferred functions.
func LoadType(ctx context.Context, id int) func() (any, error) {
	l := ctx.Value(loaderKey{}).(*loader)
	l.mu.Lock()
	if _, seen := l.cache[id]; !seen && id > 0 {
		l.cache[id] = nil
		l.pending = append(l.pending, id)
	}
	l.mu.Unlock()
	return func() (any, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		if len(l.pending) > 0 && l.err == nil {
			rows, err := l.fetch(ctx, l.pending)
			l.pending = nil
			l.err = err
			for k, v := range rows {
				l.cache[k] = v
			}
		}
		if l.cache[id] == nil {
			return nil, l.err
		}
		return l.cache[id], l.err
	}
}
