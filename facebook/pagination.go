/*
 * see: https://developers.facebook.com/docs/graph-api/using-graph-api/paging
 */

package facebook

type Pagination struct {
	Cursors  PaginationCursors `json:"cursors"`
	Next     string            `json:"next"`
	Previous string            `json:"previous"`
}
type PaginationCursors struct {
	Before string `json:"before"`
	After  string `json:"after"`
}
