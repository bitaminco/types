/*
 * how bitamin connects to zoho crm
 * an organization connects its zoho account through zoho's oauth consent
 * screen (embedded signup); the code it returns is exchanged for tokens
 * see: https://www.zoho.com/accounts/protocol/oauth/web-server-applications.html
 */

package zoho

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformZoho

// auth type in core.organization_platform_credentials
// the access token is used as an api key (sent as a bearer token)
// replace it whenever it renews it with the refresh token
const AuthType = core.AuthTypeAPIKey

// decrypted 'auth_config' of core.organization_platform_credentials
// 'api_domain' and 'accounts_server' depend on the data center of the
// organization's zoho account; the access token expires in an hour and is
// renewed with the refresh token
type AuthConfig struct {
	APIDomain      string `json:"api_domain"`
	AccountsServer string `json:"accounts_server"`
	RefreshToken   string `json:"refresh_token"`
	AccessToken    string `json:"access_token"`
}

//
// embedded signup
//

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
