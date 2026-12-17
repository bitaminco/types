/*
 * how bitamin connects to whatsapp
 * a whatsapp business account is onboarded through facebook's embedded signup,
 * and is reached with the facebook token it returns (see facebook/auth.go)
 *
 * embedded signup for whatsapp business accounts
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/implementation
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#request
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#step-3-register-the-customers-phone-number
 */

package whatsapp

import (
	"github.com/bitaminco/types/core"
	"github.com/bitaminco/types/facebook"
)

// platform name in core.platform_type
const Platform = core.PlatformWhatsApp

// auth type in core.organization_platform_credentials
const AuthType = facebook.AuthType

// decrypted 'auth_config' of core.organization_platform_credentials
type AuthConfig = facebook.AuthConfig

//
// embedded signup
//

// data from the completion of the event
// or the error if failure/abandonment
type ESMessageEvent struct {
	Data    ESMessageEventData `json:"data"`
	Type    string             `json:"type"`
	Event   string             `json:"event"`
	Version int                `json:"version"`
}

// data from the embedded signup event
// or the error if failure/abandonment
type ESMessageEventData struct {
	PhoneNumberID       string   `json:"phone_number_id"`
	WabaID              string   `json:"waba_id"`
	BusinessID          string   `json:"business_id"`
	CurrentStep         string   `json:"current_step"` // abandonment
	Timestamp           string   `json:"timestamp"`    // failure
	ErrorMessage        string   `json:"error_message"`
	ErrorID             string   `json:"error_id"`
	SessionID           string   `json:"session_id"`
	ErrorCode           int      `json:"error_code"`
	AdAccountIDs        []string `json:"ad_account_ids"`
	PageIDs             []string `json:"page_ids"`
	DatasetIDs          []string `json:"dataset_ids"`
	CatalogIDs          []string `json:"catalog_ids"`
	InstagramAccountIDs []string `json:"instagram_account_ids"`
	WabaIDs             []string `json:"waba_ids"`

	// version 5, which has no waba_id
	IsOnBizApp          bool     `json:"is_on_biz_app"`
	MessagingAccountIDs []string `json:"messaging_account_ids"`
	PrimaryWaacIDs      []string `json:"primary_waac_ids"` // empty until Meta gives out WhatsApp account ids
}

// coexistence account -smb app data sync response
type SMBAppDataSyncResponse struct {
	MessagingProduct string `json:"messaging_product"`
	RequestID        string `json:"request_id"`
}
