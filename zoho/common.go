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
	PerPage           int     `json:"per_page"`
	NextPageToken     *string `json:"next_page_token"`
	Count             int     `json:"count"`
	SortBy            string  `json:"sort_by"`
	Page              int     `json:"page"`
	PreviousPageToken *string `json:"previous_page_token"`
	PageTokenExpiry   *string `json:"page_token_expiry"`
	SortOrder         string  `json:"sort_order"`
	MoreRecords       bool    `json:"more_records"`
}

// record action status
type RecordActionStatus struct {
	Code    string         `json:"code"`
	Details map[string]any `json:"details"`
	Message string         `json:"message"`
	Status  string         `json:"status"`
}
