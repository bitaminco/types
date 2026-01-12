package waba

import (
	facebook "github.com/bitaminco/types/facebook"
)

/*
 *
 * account - fetch
 *
 */

// get a list of WhatsApp Business Accounts owned by a business
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/business/owned-whatsapp-business-accounts

// business account details
type WabaAccountFetchResponse struct {
	Data   []WabaAccount        `json:"data"`
	Paging *facebook.Pagination `json:"paging,omitempty"`
}
type WabaAccount struct {
	ID                         string                  `json:"id"`
	Name                       string                  `json:"name,omitempty"`
	AccountReviewStatus        string                  `json:"account_review_status,omitempty"`
	Currency                   string                  `json:"currency,omitempty"`
	Country                    string                  `json:"country,omitempty"`
	TimezoneID                 string                  `json:"timezone_id,omitempty"`
	BusinessVerificationStatus string                  `json:"business_verification_status,omitempty"`
	OnBehalfOfBusinessInfo     *OnBehalfOfBusinessInfo `json:"on_behalf_of_business_info,omitempty"`
	SubscribedApps             *SubscribedApps         `json:"subscribed_apps,omitempty"`
}
type OnBehalfOfBusinessInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Type   string `json:"type"`
}
type SubscribedApps struct {
	Data []SubscribedApp `json:"data"`
}
type SubscribedApp struct {
	WhatsappBusinessApiData WhatsappBusinessApiData `json:"whatsapp_business_api_data"`
}
type WhatsappBusinessApiData struct {
	Link string `json:"link"`
	Name string `json:"name"`
	ID   string `json:"id"`
}
