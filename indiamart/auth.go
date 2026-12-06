/*
 * how bitamin connects to indiamart
 * an organization enters the api key of its indiamart lead manager account
 * see: https://help.indiamart.com/knowledge-base/lms-crm-integration-v2/
 */

package indiamart

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformIndiamart

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeAPIKey

// decrypted 'auth_config' of core.organization_platform_credentials
type AuthConfig struct {
	APIKey string `json:"api_key"`
}
