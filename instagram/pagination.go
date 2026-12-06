/*
 * how instagram pages its list responses
 * the instagram api is part of the graph api, so its lists carry the
 * graph api 'paging' object
 * see: https://developers.facebook.com/docs/graph-api/using-graph-api/paging
 */

package instagram

import "github.com/bitaminco/types/facebook"

type Pagination = facebook.Pagination
type PaginationCursors = facebook.PaginationCursors
