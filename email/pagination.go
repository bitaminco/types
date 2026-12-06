/*
 * how amazon ses pages its list responses
 * a list request takes 'PageSize' and 'NextToken' in its body; the response
 * carries a 'NextToken' next to its items for as long as there are more
 * see: https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_ListEmailIdentities.html
 */

package email

// pagination of a list request
// 'NextToken' is the one returned by the previous response
type PaginationRequest struct {
	PageSize  int    `json:"PageSize,omitempty"`
	NextToken string `json:"NextToken,omitempty"`
}

// pagination of a list response
// 'NextToken' is empty on the last page
type Pagination struct {
	NextToken string `json:"NextToken"`
}
