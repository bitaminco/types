/*
 * how bitamin connects to busy
 * an organization's Busy connector calls the wamd server with the organization's phone
 * and this api key; the key is stored as a busy credential of the organization
 */

package busy

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformBusy

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeAPIKey

// decrypted 'auth_config' of core.organization_platform_credentials
type AuthConfig struct {
	APIKey string `json:"api_key"`
}
