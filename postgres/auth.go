/*
 * how bitamin connects to postgres
 * an organization enters the connection details of its own postgres
 * database, and bitamin connects to it as that user
 * see: https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-PARAMKEYWORDS
 */

package postgres

import "github.com/bitaminco/types/core"

// platform name in core.platform_type
const Platform = core.PlatformPostgres

// auth type in core.organization_platform_credentials
const AuthType = core.AuthTypeBasic

// decrypted 'auth_config' of core.organization_platform_credentials
// every field is a string, 'port' included ("5432")
// 'ssl_mode' is the sslmode of the connection ("require", "verify-full", ...)
type AuthConfig struct {
	Host         string `json:"host"`
	Port         string `json:"port"`
	DatabaseName string `json:"database_name"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	SSLMode      string `json:"ssl_mode"`
}
