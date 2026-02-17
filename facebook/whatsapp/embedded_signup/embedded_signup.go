/*
 * embedded signup for whatsapp business accounts
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/implementation
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#request
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#step-3-register-the-customers-phone-number
 */

package es

//
// es types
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
}

//
// other types
//

// access token response
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// debug token response
type DebugTokenResponse struct {
	AppID               string           `json:"app_id"`
	Type                string           `json:"type"`
	Application         string           `json:"application"`
	UserID              string           `json:"user_id"`
	DataAccessExpiresAt int64            `json:"data_access_expires_at"`
	ExpiresAt           int64            `json:"expires_at"`
	IssuedAt            int64            `json:"issued_at"`
	IsValid             bool             `json:"is_valid"`
	Scopes              []string         `json:"scopes"`
	GranularScopes      []GranularScopes `json:"granular_scopes"`
}
type GranularScopes struct {
	Scope     string   `json:"scope"`
	TargetIDs []string `json:"target_ids"`
}

// coexistence account -smb app data sync response
type SMBAppDataSyncResponse struct {
	MessagingProduct string `json:"messaging_product"`
	RequestID        string `json:"request_id"`
}
