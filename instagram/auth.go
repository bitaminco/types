/*
 * how bitamin connects to instagram
 *
 * an organization's instagram accounts are returned by facebook's embedded
 * signup ('instagram_account_ids' of whatsapp.ESMessageEventData) and belong
 * to its facebook business portfolio, so they are reached with the facebook
 * token (see facebook/auth.go)
 *
 * an instagram professional account can also be connected on its own, with
 * business login for instagram: the token types of that flow are below
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/business-login
 */

package instagram

import (
	"github.com/bitaminco/types/core"
	"github.com/bitaminco/types/facebook"
)

// platform name in core.platform_type
const Platform = core.PlatformInstagram

// auth type in core.organization_platform_credentials
const AuthType = facebook.AuthType

// decrypted 'auth_config' of core.organization_platform_credentials
type AuthConfig = facebook.AuthConfig

//
// business login for instagram
//

// short-lived token response
// POST https://api.instagram.com/oauth/access_token
// the code from the authorization redirect (valid for an hour, and usable
// once) is exchanged for a short-lived token
type ShortLivedTokenResponse struct {
	Data []ShortLivedToken `json:"data"`
}
type ShortLivedToken struct {
	AccessToken string `json:"access_token"`
	UserID      string `json:"user_id"`
	Permissions string `json:"permissions"` // comma separated
}

// error response of the short-lived token request
type TokenErrorResponse struct {
	ErrorType    string `json:"error_type"`
	Code         int    `json:"code"`
	ErrorMessage string `json:"error_message"`
}

// long-lived token response
// GET https://graph.instagram.com/access_token         (grant_type=ig_exchange_token)
// GET https://graph.instagram.com/refresh_access_token (grant_type=ig_refresh_token)
// a long-lived token is valid for 60 days, and can be refreshed once it
// is a day old
type LongLivedTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"` // seconds
}
