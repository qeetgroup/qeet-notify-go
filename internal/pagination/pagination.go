// Package pagination holds the generic offset-walking iterator shared by
// every resource's All() method. Kept pure and dependency-free so it's
// unit-tested in isolation from any real HTTP transport.
//
// Qeet Notify list endpoints are offset/limit paginated (not cursor based):
// they accept ?limit=&offset= and return a page plus a "total". Paging here
// relies on the standard offset EOF signal — a page shorter than the requested
// size means the collection is exhausted — which is correct whether "total"
// is a global count (subscribers, notifications, audit logs) or just the page
// length (templates, workflows).
package pagination

import (
	"context"
	"iter"
)

// Paginate walks offset-paginated pages lazily, yielding one item at a time
// starting at startOffset. fetchPage returns a page's items for a given
// (limit, offset). Paging stops when a page comes back shorter than pageSize.
// On error it yields a single (zero, err) and stops. Breaking out of the range
// loop stops paging immediately.
func Paginate[T any](
	ctx context.Context,
	pageSize, startOffset int,
	fetchPage func(ctx context.Context, limit, offset int) ([]T, error),
) iter.Seq2[T, error] {
	if pageSize <= 0 {
		pageSize = 50
	}
	if startOffset < 0 {
		startOffset = 0
	}
	return func(yield func(T, error) bool) {
		offset := startOffset
		for {
			items, err := fetchPage(ctx, pageSize, offset)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, it := range items {
				if !yield(it, nil) {
					return
				}
			}
			offset += len(items)
			// A short (or empty) page is the offset-pagination EOF signal.
			if len(items) < pageSize {
				return
			}
		}
	}
}
