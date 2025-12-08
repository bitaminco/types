/*
 * see: https://developers.facebook.com/docs/graph-api/using-graph-api/paging
 */

package facebook

type Pagination struct {
	Cursors  PaginationCursors `json:"cursors,omitempty"`
	Next     string            `json:"next,omitempty"`
	Previous string            `json:"previous,omitempty"`
}
type PaginationCursors struct {
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}
