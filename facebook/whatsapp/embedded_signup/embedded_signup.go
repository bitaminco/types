/*
 * embedded signup for whatsapp business accounts
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/implementation
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#request
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#step-3-register-the-customers-phone-number
 */

package es

import "time"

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
	PhoneNumberID string   `json:"phone_number_id"`
	WABAID        string   `json:"waba_id"`
	BusinessID    string   `json:"business_id"`
	AdAccountIDs  []string `json:"ad_account_ids"`
	PageIDs       []string `json:"page_ids"`
	DatasetIDs    []string `json:"dataset_ids"`
	// abandonment
	CurrentStep string `json:"current_step"`
	// failure
	ErrorMessage string    `json:"error_message"`
	ErrorID      string    `json:"error_id"`
	SessionID    string    `json:"session_id"`
	Timestamp    time.Time `json:"timestamp"`
}

// debug token response
type ESDebugTokenResponse struct {
	AppID               string           `json:"app_id"`
	Type                string           `json:"type"`
	Application         string           `json:"application"`
	DataAccessExpiresAt int64            `json:"data_access_expires_at"`
	ExpiresAt           int64            `json:"expires_at"`
	IsValid             bool             `json:"is_valid"`
	IssuedAt            int64            `json:"issued_at"`
	Scopes              []string         `json:"scopes"`
	GranularScopes      []GranularScopes `json:"granular_scopes"`
	UserID              string           `json:"user_id"`
}
type GranularScopes struct {
	Scope     string   `json:"scope"`
	TargetIDs []string `json:"target_ids"`
}

// get phone numbers
type ESPhoneNumbersResponse struct {
	ID                   string               `json:"id"`
	VerifiedName         string               `json:"verified_name"`
	DisplayPhoneNumber   string               `json:"display_phone_number"`
	QualityRating        string               `json:"quality_rating"`
	PlatformType         string               `json:"platform_type"`
	Throughput           Throughput           `json:"throughput"`
	LastOnboardTime      string               `json:"last_onboard_time"`
	WebhookConfiguration WebhookConfiguration `json:"webhook_configuration"`
}
type Throughput struct {
	Level string `json:"level"`
}
type WebhookConfiguration struct {
	Application string `json:"application"`
}
