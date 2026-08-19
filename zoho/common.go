package zoho

// record write request
type RecordWriteRequest[T any] struct {
	Data []T `json:"data"`
}

// records response
type RecordsResponse[T any] struct {
	Data []T        `json:"data"`
	Info Pagination `json:"info"`
}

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

// record action status
type RecordActionStatus struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  string         `json:"status"`
	Details map[string]any `json:"details"`
}
