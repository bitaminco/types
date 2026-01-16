package waba

import (
	facebook "github.com/bitaminco/types/facebook"
)

/*
 *
 * template - fetch
 *
 */

// get a list of templates for a WhatsApp Business Account
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/whatsapp-business-account/template-api#get-version-waba-id-message-templates
type TemplatesFetchResponse struct {
	Data   []TemplateDetailsResponse `json:"data"`
	Paging *facebook.Pagination      `json:"paging"`
}

// response type for getting details of a single template
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/whatsapp-business-account/template-api#get-version-template-id
type TemplateDetailsResponse struct {
	TemplateID      string                    `json:"id"`
	Name            string                    `json:"name"`
	Language        string                    `json:"language"`
	Status          string                    `json:"status"`
	Category        string                    `json:"category"`
	ParameterFormat string                    `json:"parameter_format"`
	Components      []CreateComponentWithCard `json:"components"`
}

/*
 *
 * template - manage
 *
 */
// template edit response
type TemplateEditResponse struct {
	IsSuccess        bool   `json:"success"`
	WhatsappID       string `json:"id"`
	TemplateName     string `json:"name"`
	TemplateCategory string `json:"category"`
}

/*
 *
 * template - create
 *
 */

// main type for creating a template
type TemplateCreateRequest struct {
	CreateBase
	Components []CreateComponentWithCard `json:"components"`
}

// base type for creating a template
type CreateBase struct {
	Name                       string                              `json:"name"`
	Category                   string                              `json:"category"`
	SubCategory                string                              `json:"sub_category"`
	AllowCategoryChange        bool                                `json:"allow_category_change"`
	ParameterFormat            string                              `json:"parameter_format"`
	Language                   string                              `json:"language"`
	MessageSendTTLSeconds      int                                 `json:"message_send_ttl_seconds"`
	LibraryTemplateName        string                              `json:"library_template_name"`
	LibraryTemplateButtonInput []CreateLibraryTemplateButtonInputs `json:"library_template_button_inputs"`
	LibraryTemplateBodyInputs  []CreateLibraryTemplateBodyInputs   `json:"library_template_body_inputs"`
}

// component with card
type CreateComponentWithCard struct {
	CreateLibraryTemplateBodyInputs
	Type             string            `json:"type"`
	Format           string            `json:"format"`
	Text             string            `json:"text"`
	Example          *Example          `json:"example"`
	LimitedTimeOffer *LimitedTimeOffer `json:"limited_time_offer"`
	Buttons          []CreateButton    `json:"buttons"`
	Cards            []CreateCard      `json:"cards"`
}

// card
type CreateCard struct {
	Components []CreateComponentInCards `json:"components"`
}

/*
 * component without cards
 * combined header, body, footer and button
 * into a combined type to fit the WhatsApp API payload requirement
 * for creating a template
 * button types: QUICK_REPLY, URL, PHONE_NUMBER, OTP, MPM, CATALOG, FLOW, VOICE_CALL, APP
 */
type CreateComponentInCards struct {
	Type             string            `json:"type"`
	Format           string            `json:"format"`
	Text             string            `json:"text"`
	Example          *Example          `json:"example"`
	LimitedTimeOffer *LimitedTimeOffer `json:"limited_time_offer"`
	Buttons          []CreateButton    `json:"buttons"`
}

// example type for specifying example values for the template
type Example struct {
	HeaderText            []string                 `json:"header_text"`
	HeaderTextNamedParams []ExampleTextNamedParams `json:"header_text_named_params"`
	HeaderHandle          []string                 `json:"header_handle"`
	BodyText              [][]string               `json:"body_text"`
	BodyTextNamedParams   []ExampleTextNamedParams `json:"body_text_named_params"`
}
type ExampleTextNamedParams struct {
	ParamName string `json:"param_name"`
	Example   string `json:"example"`
}

// limited time offer
type LimitedTimeOffer struct {
	Text          string `json:"text"`
	HasExpiration bool   `json:"has_expiration"`
}

// template library body input
// optional data during creation of a template from a library template
// these are optional fields for the body component
type CreateLibraryTemplateBodyInputs struct {
	AddContactNumber          bool `json:"add_contact_number"`
	AddLearnMoreLink          bool `json:"add_learn_more_link"`
	AddSecurityRecommendation bool `json:"add_security_recommendation"`
	AddTrackPackageLink       bool `json:"add_track_package_link"`
	CodeExpirationMinutes     int  `json:"code_expiration_minutes"`
}

// template library button input
// optional data during creation of a template from a library template
// these are optional fields for the button component.
type CreateLibraryTemplateButtonInputs struct {
	Type                 string                                           `json:"type"`
	Phone                string                                           `json:"phone_number"`
	URL                  *CreateLibraryTemplateButtonInputURL             `json:"url"`
	OTPType              string                                           `json:"otp_type"`
	ZeroTapTermsAccepted bool                                             `json:"zero_tap_terms_accepted"`
	SupportedApps        []CreateLibraryTemplateButtonInputsSupportedApps `json:"supported_apps"`
}
type CreateLibraryTemplateButtonInputURL struct {
	Base_URL         string `json:"url"`
	URLSuffixExample string `json:"url_suffix_example"`
}
type CreateLibraryTemplateButtonInputsSupportedApps struct {
	PackageName   string `json:"package_name"`
	SignatureHash string `json:"signature_hash"`
}

// button
type CreateButton struct {
	Type                 string                      `json:"type"`
	Text                 string                      `json:"text"`
	PhoneNumber          string                      `json:"phone_number"`
	URL                  string                      `json:"url"`
	Example              []string                    `json:"example"`
	AutofillText         string                      `json:"autofill_text"`
	ZeroTapTermsAccepted bool                        `json:"zero_tap_terms_accepted"`
	OTPType              string                      `json:"otp_type"`
	PackageName          string                      `json:"package_name"`
	SignatureHash        string                      `json:"signature_hash"`
	SupportedApps        []CreateButtonSupportedApps `json:"supported_apps"`
}
type CreateButtonSupportedApps struct {
	PackageName   string `json:"package_name"`
	SignatureHash string `json:"signature_hash"`
}

/*
 * template - create response
 * see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/components
 * see: https://developers.facebook.com/docs/graph-api/reference/whats-app-business-account/message_templates#Creating
 */

// response from creating a template
type TemplateCreateResponse struct {
	TemplateCreateResponseSuccess
	Error *TemplateCreateResponseError `json:"error"`
}

// success response
type TemplateCreateResponseSuccess struct {
	WhatsappID string `json:"id"`
	Status     string `json:"status"`
	Category   string `json:"category"`
}

// error response
type TemplateCreateResponseError struct {
	Message        string `json:"message"`
	Type           string `json:"type"`
	Code           int    `json:"code"`
	Subcode        int    `json:"subcode"`
	IsTransient    bool   `json:"is_transient"`
	ErrorUserTitle string `json:"error_user_title"`
	ErrorUserMsg   string `json:"error_user_msg"`
	FBtraceID      string `json:"fbtrace_id"`
}
