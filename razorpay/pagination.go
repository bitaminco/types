/*
 * how razorpay pages its list responses
 * a list request takes 'count' (how many, 10 by default, 100 at most) and
 * 'skip' (how many to skip) as query parameters; the response is a collection
 * see: https://razorpay.com/docs/api/orders/fetch-all/
 */

package razorpay

// a list response
// 'entity' is always "collection"; 'count' is the number of items returned
type Collection[T any] struct {
	Entity string `json:"entity"`
	Count  int    `json:"count"`
	Items  []T    `json:"items"`
}
