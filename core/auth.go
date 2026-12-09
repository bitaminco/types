/*
 * how an organization's credentials for a platform are described
 * mirrors the checks on 'core.organization_platform_credentials'
 * (github.com/bitaminco/database, migrations/00008_core_organizations.sql)
 *
 * the 'auth_config' column is encrypted json whose shape depends on the platform:
 * it is the AuthConfig type in the auth.go of that platform's directory
 */
package core

// a value of core.organization_platform_credentials.auth_type
type AuthType string

const (
	AuthTypeOAuth2                  AuthType = "oauth2"
	AuthTypeOAuth2ClientCredentials AuthType = "oauth2_client_credentials"
	AuthTypeAPIKey                  AuthType = "api_key"
	AuthTypeBasic                   AuthType = "basic"
	AuthTypeCustom                  AuthType = "custom"
	AuthTypeNone                    AuthType = "none"
)

// a value of core.organization_platform_credentials.platform_connection_protocol
type ConnectionProtocol string

const (
	ConnectionProtocolHTTPS    ConnectionProtocol = "https"
	ConnectionProtocolMCP      ConnectionProtocol = "mcp"
	ConnectionProtocolPostgres ConnectionProtocol = "postgres" // the postgres wire protocol
)
