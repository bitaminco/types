/*
 * how zoho crm pages its list responses
 * a list response carries an 'info' object next to its 'data'
 * see: https://www.zoho.com/crm/developer/docs/api/v8/get-records.html
 */

package zoho

// pagination
type Pagination struct {
	SortBy            string  `json:"sort_by"`
	SortOrder         string  `json:"sort_order"`
	MoreRecords       bool    `json:"more_records"`
	PerPage           int     `json:"per_page"`
	Count             int     `json:"count"`
	Page              int     `json:"page"`
	NextPageToken     *string `json:"next_page_token"`
	PreviousPageToken *string `json:"previous_page_token"`
	PageTokenExpiry   *string `json:"page_token_expiry"`
}
