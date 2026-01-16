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
	Paging *facebook.Pagination `json:"paging"`
}
type WabaAccount struct {
	ID                         string                  `json:"id"`
	Name                       string                  `json:"name"`
	AccountReviewStatus        string                  `json:"account_review_status"`
	Currency                   string                  `json:"currency"`
	Country                    string                  `json:"country"`
	TimezoneID                 string                  `json:"timezone_id"`
	BusinessVerificationStatus string                  `json:"business_verification_status"`
	OnBehalfOfBusinessInfo     *OnBehalfOfBusinessInfo `json:"on_behalf_of_business_info"`
	SubscribedApps             *SubscribedApps         `json:"subscribed_apps"`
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
