/*
 * how whatsapp pages its list responses
 * the whatsapp business management api is part of the graph api,
 * so its lists carry the graph api 'paging' object
 * see: https://developers.facebook.com/docs/graph-api/using-graph-api/paging
 */

package whatsapp

import "github.com/bitaminco/types/facebook"

type Pagination = facebook.Pagination
type PaginationCursors = facebook.PaginationCursors
