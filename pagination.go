// Every listable resource exposes an All(ctx, ...) method returning an
// iter.Seq2[T, error] (Go 1.23+ range-over-func), walking offset pages lazily
// via internal/pagination.Paginate. Range over it and check the error on each
// step; breaking out of the loop stops paging immediately:
//
//	for sub, err := range client.Subscribers.All(ctx, qeetnotify.ListParams{}) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(sub.ExternalID)
//	}
//
// The individual All() methods live alongside each resource's other methods
// (e.g. SubscribersService.All in subscribers.go), not in this file — this
// file exists only to hold that shared doc comment and the ListParams type.
package qeetnotify

// ListParams controls a List call's page window. Both fields are optional; the
// backend defaults Limit to 50 (max 200) and Offset to 0. When passed to an
// All() iterator, Limit is the page size and Offset is where paging starts.
type ListParams struct {
	Limit  int
	Offset int
}

// defaultPageSize is the page size an All() iterator uses when ListParams.Limit
// is unset — matching the backend's own default.
const defaultPageSize = 50
