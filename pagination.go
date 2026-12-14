package podcastdata

import (
	"context"
	"errors"
)

type cursorMeta interface {
	cursor() (bool, *string)
}

// Page is one page of a list.
type Page[T any, M cursorMeta] struct {
	Data  []T `json:"data"`
	Meta  M   `json:"meta"`
	fetch func(ctx context.Context, cursor *string) (*Page[T, M], error)
	used  *string
}

// HasNextPage reports whether another page follows this one.
func (p *Page[T, M]) HasNextPage() bool {
	more, next := p.Meta.cursor()
	if p.used != nil && next != nil && *p.used == *next {
		return false
	}
	return more && next != nil
}

// GetNextPage fetches the page after this one. It returns ErrNoMorePages when HasNextPage is false.
func (p *Page[T, M]) GetNextPage(ctx context.Context) (*Page[T, M], error) {
	_, next := p.Meta.cursor()
	if !p.HasNextPage() || p.fetch == nil {
		return nil, ErrNoMorePages
	}
	page, err := p.fetch(ctx, next)
	if err != nil {
		return nil, err
	}
	page.used = next
	return page, nil
}

// ErrNoMorePages is returned by Page.GetNextPage after the last page.
var ErrNoMorePages = errors.New("podcastdata: no more pages")

// Iter walks every item across pages:
//
//	for iter.Next() { item := iter.Current() }
//	if err := iter.Err(); err != nil { ... }
type Iter[T any] struct {
	ctx     context.Context
	first   func(ctx context.Context) ([]T, func(ctx context.Context) ([]T, error), error)
	next    func(ctx context.Context) ([]T, error)
	items   []T
	index   int
	current T
	started bool
	err     error
}

func newIter[T any, M cursorMeta](ctx context.Context, fetch func(ctx context.Context, cursor *string) (*Page[T, M], error)) *Iter[T] {
	var page *Page[T, M]
	advance := func(ctx context.Context) ([]T, error) {
		if !page.HasNextPage() {
			return nil, nil
		}
		next, err := page.GetNextPage(ctx)
		if err != nil {
			return nil, err
		}
		page = next
		return page.Data, nil
	}
	return &Iter[T]{
		ctx: ctx,
		first: func(ctx context.Context) ([]T, func(ctx context.Context) ([]T, error), error) {
			first, err := fetch(ctx, nil)
			if err != nil {
				return nil, nil, err
			}
			page = first
			return page.Data, advance, nil
		},
	}
}

// Next advances to the next item and reports whether there is one.
func (it *Iter[T]) Next() bool {
	if it.err != nil {
		return false
	}
	if !it.started {
		it.started = true
		items, next, err := it.first(it.ctx)
		if err != nil {
			it.err = err
			return false
		}
		it.items, it.next = items, next
	}
	for it.index >= len(it.items) {
		items, err := it.next(it.ctx)
		if err != nil {
			it.err = err
			return false
		}
		if items == nil {
			return false
		}
		it.items, it.index = items, 0
	}
	it.current = it.items[it.index]
	it.index++
	return true
}

// Current returns the item Next moved to.
func (it *Iter[T]) Current() T { return it.current }

// Err returns the error that stopped the iteration, if any.
func (it *Iter[T]) Err() error { return it.err }
