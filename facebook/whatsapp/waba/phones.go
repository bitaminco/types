package waba

import (
	facebook "github.com/bitaminco/types/facebook"
)

/*
 *
 * phone numbers - fetch
 *
 */

// get a list of phone numbers for a WhatsApp Business Account
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/whatsapp-business-account/phone-number-management-api
type PhoneNumbersFetchResponse struct {
	Data   []PhoneNumber        `json:"data"`
	Paging *facebook.Pagination `json:"paging"`
}
type PhoneNumber struct {
	ID                                    string                   `json:"id"`
	DisplayPhoneNumber                    string                   `json:"display_phone_number"`
	AccountMode                           string                   `json:"account_mode"`
	Status                                string                   `json:"status"`
	CountryCode                           string                   `json:"country_code"`
	CountryDialCode                       string                   `json:"country_dial_code"`
	MessagingLimitTier                    string                   `json:"messaging_limit_tier"`
	PlatformType                          string                   `json:"platform_type"`
	HostPlatform                          string                   `json:"host_platform"`
	VerifiedName                          string                   `json:"verified_name"`
	NameStatus                            string                   `json:"name_status"`
	CodeVerificationStatus                string                   `json:"code_verification_status"`
	QualityRating                         string                   `json:"quality_rating"`
	WhatsappBusinessManagerMessagingLimit string                   `json:"whatsapp_business_manager_messaging_limit"`
	LastOnboardedTime                     string                   `json:"last_onboarded_time"`
	IsOfficialBusinessAccount             bool                     `json:"is_official_business_account"`
	IsOnBizApp                            bool                     `json:"is_on_biz_app"`
	OfficialBusinessAccount               *OfficialBusinessAccount `json:"official_business_account"`
	Throughput                            *Throughput              `json:"throughput"`
	WebhookConfiguration                  *WebhookConfiguration    `json:"webhook_configuration"`
}
type Throughput struct {
	Level string `json:"level"`
}
type WebhookConfiguration struct {
	Application string `json:"application"`
}
type OfficialBusinessAccount struct {
	OBAStatus string `json:"oba_status"`
}
