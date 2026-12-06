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
type AuthConfig struct {
	ProviderAgentID      string  `json:"provider_agent_id"`
	ServiceKey           string  `json:"service_key"`
	AccessToken          string  `json:"access_token"`
	AccessTokenExpiresAt *string `json:"access_token_expires_at"`
}
