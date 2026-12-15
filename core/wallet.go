/*
 * how an organization's tokens are held and moved
 * mirrors 'core.token_type' and the checks on 'core.organization_wallet_transactions'
 * (github.com/bitaminco/database, migrations/00004_types.sql, 00008_core_organizations.sql)
 */
package core

// a value of core.token_type: one wallet row per organization and token type
type TokenType string

const (
	TokenTypeBitamin   TokenType = "bitamin" // bitamin's own platform token
	TokenTypeWhatsApp  TokenType = "whatsapp"
	TokenTypeRCS       TokenType = "rcs"
	TokenTypeEmail     TokenType = "email"
	TokenTypeSMS       TokenType = "sms"
	TokenTypeAI        TokenType = "ai"
	TokenTypeInstagram TokenType = "instagram"
)

// a value of core.organization_wallet_transactions.transaction_type
type WalletTransactionType string

const (
	WalletTransactionTypeCredit WalletTransactionType = "credit"
	WalletTransactionTypeDebit  WalletTransactionType = "debit"
)

// a value of core.organization_wallet_transactions.source: what spent the tokens
type WalletSource string

const (
	WalletSourceBot       WalletSource = "bot"
	WalletSourceTicket    WalletSource = "ticket"
	WalletSourceBroadcast WalletSource = "broadcast"
	WalletSourceAPI       WalletSource = "api"
)
