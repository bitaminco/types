/*
 * how bitamin connects to facebook (the meta graph api)
 * whatsapp and instagram are reached with the same token: see whatsapp/auth.go
 * and instagram/auth.go
 *
 * see: https://developers.facebook.com/docs/facebook-login/guides/access-tokens
 * see: https://developers.facebook.com/docs/graph-api/reference/debug_token
 */

package facebook

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformFacebook

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeOAuth2

// decrypted 'auth_config' of core.organization_platform_credentials
// the business integration system user access token of the organization,
// from the embedded signup code exchange
type AuthConfig struct {
	AccessToken string `json:"access_token"`
}

// access token response
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// debug token response
type DebugTokenResponse struct {
	AppID               string           `json:"app_id"`
	Type                string           `json:"type"`
	Application         string           `json:"application"`
	UserID              string           `json:"user_id"`
	DataAccessExpiresAt int64            `json:"data_access_expires_at"`
	ExpiresAt           int64            `json:"expires_at"`
	IssuedAt            int64            `json:"issued_at"`
	IsValid             bool             `json:"is_valid"`
	Scopes              []string         `json:"scopes"`
	GranularScopes      []GranularScopes `json:"granular_scopes"`
}
type GranularScopes struct {
	Scope     string   `json:"scope"`
	TargetIDs []string `json:"target_ids"`
}
