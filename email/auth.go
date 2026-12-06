/*
 * how bitamin connects to email
 * the provider is amazon ses (simple email service, api v2); its requests
 * are signed with the access key of an aws identity (signature version 4)
 * see: https://docs.aws.amazon.com/ses/latest/APIReference-V2/Welcome.html
 */

package email

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformEmail

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeCustom

// decrypted 'auth_config' of core.organization_platform_credentials
// 'region' is the aws region of the ses account ("ap-south-1")
type AuthConfig struct {
	Region          string `json:"region"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
}
