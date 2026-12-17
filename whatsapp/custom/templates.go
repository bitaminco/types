package custom

import (
	"encoding/json"

	"github.com/bitaminco/types/whatsapp"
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
	Paging *whatsapp.Pagination      `json:"paging"`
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
	Components []CreateComponentWithCard `json:"components,omitempty"`
}

// base type for creating a template
type CreateBase struct {
	Name                       string                              `json:"name,omitempty"`
	Category                   string                              `json:"category,omitempty"`
	SubCategory                string                              `json:"sub_category,omitempty"`
	AllowCategoryChange        bool                                `json:"allow_category_change,omitempty"`
	ParameterFormat            string                              `json:"parameter_format,omitempty"`
	Language                   string                              `json:"language,omitempty"`
	MessageSendTTLSeconds      int                                 `json:"message_send_ttl_seconds,omitempty"`
	LibraryTemplateName        string                              `json:"library_template_name,omitempty"`
	LibraryTemplateButtonInput []CreateLibraryTemplateButtonInputs `json:"library_template_button_inputs,omitempty"`
	LibraryTemplateBodyInputs  []CreateLibraryTemplateBodyInputs   `json:"library_template_body_inputs,omitempty"`
	DisplayFormat              string                              `json:"display_format,omitempty"` // ORDER_DETAILS
	ProductSetID               string                              `json:"product_set_id,omitempty"`
	OptimizationSpec           json.RawMessage                     `json:"optimization_spec,omitempty"` // marketing budget, schedule and audience
}

// component with card
type CreateComponentWithCard struct {
	CreateLibraryTemplateBodyInputs
	Type             string            `json:"type,omitempty"`
	Format           string            `json:"format,omitempty"`
	Text             string            `json:"text,omitempty"`
	Example          *Example          `json:"example,omitempty"`
	LimitedTimeOffer *LimitedTimeOffer `json:"limited_time_offer,omitempty"`
	Buttons          []CreateButton    `json:"buttons,omitempty"`
	Cards            []CreateCard      `json:"cards,omitempty"`
}

// card
type CreateCard struct {
	Components []CreateComponentInCards `json:"components,omitempty"`
}

/*
 * component without cards
 * combined header, body, footer and button
 * into a combined type to fit the WhatsApp API payload requirement
 * for creating a template
 * button types: QUICK_REPLY, URL, PHONE_NUMBER, OTP, MPM, CATALOG, FLOW, VOICE_CALL, APP
 */
type CreateComponentInCards struct {
	Type             string            `json:"type,omitempty"`
	Format           string            `json:"format,omitempty"`
	Text             string            `json:"text,omitempty"`
	Example          *Example          `json:"example,omitempty"`
	LimitedTimeOffer *LimitedTimeOffer `json:"limited_time_offer,omitempty"`
	Buttons          []CreateButton    `json:"buttons,omitempty"`
}

// example type for specifying example values for the template
type Example struct {
	HeaderText            []string                 `json:"header_text,omitempty"`
	HeaderTextNamedParams []ExampleTextNamedParams `json:"header_text_named_params,omitempty"`
	HeaderHandle          []string                 `json:"header_handle,omitempty"`
	BodyText              [][]string               `json:"body_text,omitempty"`
	BodyTextNamedParams   []ExampleTextNamedParams `json:"body_text_named_params,omitempty"`
}
type ExampleTextNamedParams struct {
	ParamName string `json:"param_name,omitempty"`
	Example   string `json:"example,omitempty"`
}

// limited time offer
type LimitedTimeOffer struct {
	Text          string `json:"text,omitempty"`
	HasExpiration bool   `json:"has_expiration,omitempty"`
}

// template library body input
// optional data during creation of a template from a library template
// these are optional fields for the body component
type CreateLibraryTemplateBodyInputs struct {
	AddContactNumber          bool `json:"add_contact_number,omitempty"`
	AddLearnMoreLink          bool `json:"add_learn_more_link,omitempty"`
	AddSecurityRecommendation bool `json:"add_security_recommendation,omitempty"`
	AddTrackPackageLink       bool `json:"add_track_package_link,omitempty"`
	CodeExpirationMinutes     int  `json:"code_expiration_minutes,omitempty"`
}

// template library button input
// optional data during creation of a template from a library template
// these are optional fields for the button component.
type CreateLibraryTemplateButtonInputs struct {
	Type                 string                                           `json:"type,omitempty"`
	Phone                string                                           `json:"phone_number,omitempty"`
	URL                  *CreateLibraryTemplateButtonInputURL             `json:"url,omitempty"`
	OTPType              string                                           `json:"otp_type,omitempty"`
	ZeroTapTermsAccepted bool                                             `json:"zero_tap_terms_accepted,omitempty"`
	SupportedApps        []CreateLibraryTemplateButtonInputsSupportedApps `json:"supported_apps,omitempty"`
}
type CreateLibraryTemplateButtonInputURL struct {
	Base_URL         string `json:"url,omitempty"`
	URLSuffixExample string `json:"url_suffix_example,omitempty"`
}
type CreateLibraryTemplateButtonInputsSupportedApps struct {
	PackageName   string `json:"package_name,omitempty"`
	SignatureHash string `json:"signature_hash,omitempty"`
}

// button
type CreateButton struct {
	Type                 string                      `json:"type,omitempty"`
	Text                 string                      `json:"text,omitempty"`
	PhoneNumber          string                      `json:"phone_number,omitempty"`
	URL                  string                      `json:"url,omitempty"`
	Example              ButtonExample               `json:"example,omitempty"`
	FlowID               string                      `json:"flow_id,omitempty"`
	FlowName             string                      `json:"flow_name,omitempty"`
	FlowJSON             string                      `json:"flow_json,omitempty"`
	FlowAction           string                      `json:"flow_action,omitempty"`
	NavigateScreen       string                      `json:"navigate_screen,omitempty"`
	AutofillText         string                      `json:"autofill_text,omitempty"`
	ZeroTapTermsAccepted bool                        `json:"zero_tap_terms_accepted,omitempty"`
	OTPType              string                      `json:"otp_type,omitempty"`
	PackageName          string                      `json:"package_name,omitempty"`
	SignatureHash        string                      `json:"signature_hash,omitempty"`
	SupportedApps        []CreateButtonSupportedApps `json:"supported_apps,omitempty"`
	ParamName            string                      `json:"param_name,omitempty"`
	AppDeepLink          *CreateButtonAppDeepLink    `json:"app_deep_link,omitempty"`
	BookingURL           *CreateButtonBookingURL     `json:"booking_url,omitempty"`
	BookingManagementURL *CreateButtonBookingURL     `json:"booking_management_url,omitempty"`
	Notes                *CreateButtonNotes          `json:"notes,omitempty"`           // booking status button
	PaymentSetting       json.RawMessage             `json:"payment_setting,omitempty"` // payments
}
type CreateButtonAppDeepLink struct {
	MetaAppID                   json.RawMessage `json:"meta_app_id,omitempty"` // a number, kept as sent
	AndroidDeepLink             string          `json:"android_deep_link,omitempty"`
	AndroidFallbackPlaystoreURL string          `json:"android_fallback_playstore_url,omitempty"`
}
type CreateButtonBookingURL struct {
	URL     string   `json:"url,omitempty"`
	Example []string `json:"example,omitempty"`
}
type CreateButtonNotes struct {
	Text    string                    `json:"text,omitempty"`
	Example *CreateButtonNotesExample `json:"example,omitempty"`
}
type CreateButtonNotesExample struct {
	NotesNamedParams []ExampleTextNamedParams `json:"notes_named_params,omitempty"`
}

// a list, except for COPY_CODE, where meta documents one string
type ButtonExample []string

// accept a list or one string
func (e *ButtonExample) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil && string(data) != "null" {
		*e = ButtonExample{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(e))
}

type CreateButtonSupportedApps struct {
	PackageName   string `json:"package_name,omitempty"`
	SignatureHash string `json:"signature_hash,omitempty"`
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
	Subcode        int    `json:"error_subcode"`
	IsTransient    bool   `json:"is_transient"`
	ErrorUserTitle string `json:"error_user_title"`
	ErrorUserMsg   string `json:"error_user_msg"`
	FBtraceID      string `json:"fbtrace_id"`
}
