/*
 * how bitamin connects to rcs
 * the provider is jio (jio business messaging); an organization's rcs agents
 * are jio assistants, and each one has its own credentials
 */

package rcs

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformRCS

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeOAuth2ClientCredentials

// decrypted 'auth_config' of core.organization_platform_credentials
// the credentials of one rcs agent (rcs.organization_agents)
// 'provider_agent_id' is the jio assistant id; with 'service_key' it
// fetches the access token, which is sent as "Authorization: Bearer"
// 'access_token_expires_at' is RFC 3339, and null when jio returns no expiry
// 'client_token' is the webhook client token set for the assistant on the jio
// dashboard: jio signs every webhook with it (X-Jbm-Signature, base64 HMAC-SHA512
// of the body) and sends it in the endpoint verification request
type AuthConfig struct {
	ProviderAgentID      string  `json:"provider_agent_id"`
	ServiceKey           string  `json:"service_key"`
	ClientToken          string  `json:"client_token"`
	AccessToken          string  `json:"access_token"`
	AccessTokenExpiresAt *string `json:"access_token_expires_at"`
}
