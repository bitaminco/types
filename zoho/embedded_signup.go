package zoho

// request
type ESRequest struct {
	Location       string
	AccountsServer string
	Code           string
	RefreshToken   string
}

// response
type ESResponse struct {
	APIDomain      string `json:"api_domain"`
	AccountsServer string `json:"accounts_server"`
	RefreshToken   string `json:"refresh_token"`
	AccessToken    string `json:"access_token"`
}
