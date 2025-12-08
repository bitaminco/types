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
