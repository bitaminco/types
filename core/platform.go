/*
 * the platforms bitamin talks to
 * mirrors the 'core.platform_type' enum of the database
 * (github.com/bitaminco/database, migrations/00004_types.sql)
 *
 * every platform that has types in this module is a directory named
 * after its value here, with the following conventions:
 *   auth.go       - Platform, AuthType, AuthConfig, token exchange / embedded signup
 *   bot.go        - the bot node subtypes of the platform and their config
 *   custom/       - platform-specific types grouped by resource, such as WhatsApp accounts and media
 *   pagination.go - how the provider pages its list responses
 *   message/      - send and webhook types (messaging platforms only)
 * anything else in the directory is one file per provider resource
 */
package core

// a value of core.platform_type
type Platform string

const (
	PlatformWAMD      Platform = "wamd"
	PlatformFacebook  Platform = "facebook"
	PlatformWhatsApp  Platform = "whatsapp"
	PlatformRCS       Platform = "rcs"
	PlatformInstagram Platform = "instagram"
	PlatformEmail     Platform = "email"
	PlatformTelegram  Platform = "telegram"
	PlatformSlack     Platform = "slack"
	PlatformDiscord   Platform = "discord"
	PlatformTally     Platform = "tally"
	PlatformBusy      Platform = "busy"
	PlatformRazorpay  Platform = "razorpay"
	PlatformZoho      Platform = "zoho"
	PlatformShopify   Platform = "shopify"
	PlatformIndiamart Platform = "indiamart"
	PlatformMySQL     Platform = "mysql"
	PlatformPostgres  Platform = "postgres"
	PlatformBitamin   Platform = "bitamin" // bitamin's own platform
	PlatformCustom    Platform = "custom"  // a system with no entry of its own
)
