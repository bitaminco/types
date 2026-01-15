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
	Paging *facebook.Pagination `json:"paging,omitempty"`
}
type PhoneNumber struct {
	ID                                    string                   `json:"id"`
	DisplayPhoneNumber                    string                   `json:"display_phone_number,omitempty"`
	AccountMode                           string                   `json:"account_mode,omitempty"`
	Status                                string                   `json:"status,omitempty"`
	CountryCode                           string                   `json:"country_code,omitempty"`
	CountryDialCode                       string                   `json:"country_dial_code,omitempty"`
	MessagingLimitTier                    string                   `json:"messaging_limit_tier,omitempty"`
	PlatformType                          string                   `json:"platform_type,omitempty"`
	HostPlatform                          string                   `json:"host_platform,omitempty"`
	VerifiedName                          string                   `json:"verified_name,omitempty"`
	NameStatus                            string                   `json:"name_status,omitempty"`
	CodeVerificationStatus                string                   `json:"code_verification_status,omitempty"`
	QualityRating                         string                   `json:"quality_rating"`
	WhatsappBusinessManagerMessagingLimit string                   `json:"whatsapp_business_manager_messaging_limit,omitempty"`
	LastOnboardedTime                     string                   `json:"last_onboarded_time,omitempty"`
	IsOfficialBusinessAccount             bool                     `json:"is_official_business_account,omitempty"`
	IsOnBizApp                            bool                     `json:"is_on_biz_app,omitempty"`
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
