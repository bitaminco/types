package es

import "time"

// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/implementation
type ESMessageEvent struct {
	Data    ESMessageEventData `json:"data"`
	Type    string             `json:"type"`
	Event   string             `json:"event"`
	Version int                `json:"version"`
}

// data from the completion of the event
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

// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#request
// request body for getting the customer's system user access token
// from the exchange token received after embedded signup completion
// this exchange token has a TTL of 30 seconds
type ESCustomerAccessTokenRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Code         string `json:"code"`
}

// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider#step-3-register-the-customers-phone-number
// request body for registering the customer's phone number
type ESRegisterCustomerPhoneNumber struct {
	MessagingProduct string `json:"messaging_product"`
	Pin              string `json:"pin"`
}
