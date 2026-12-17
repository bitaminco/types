/*
 * see: https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages
 * see: https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages#examples
 *
 * not included in JSON if omitempty is used:
 * - false
 * - 0
 * - nil pointers or interfaces
 * - empty arrays, slices, maps, or strings
 * For structs, one must use a pointer to the struct for
 * it to be included as nil instead of an empty struct
 * JSON marshalling will include the dereferenced value of the
 * pointer if the pointer is not nil
 */
package components

import "encoding/json"

/*
 *
 * template
 *
 */

// main type to send a template message via the whatsapp cloud API
type SendTemplate struct {
	SendBase
	Template *SendTemplateObject `json:"template,omitempty"`
}

// template sub-component
type SendTemplateObject struct {
	Name       string                   `json:"name,omitempty"`
	Category   string                   `json:"category,omitempty"`
	Language   *SendLanguage            `json:"language,omitempty"`
	Components []SendComponentWithCards `json:"components,omitempty"`
}

// component - with cards
type SendComponentWithCards struct {
	Type       string          `json:"type,omitempty"`
	SubType    string          `json:"sub_type,omitempty"`
	Index      any             `json:"index,omitempty"` // string or int
	Parameters []SendParameter `json:"parameters,omitempty"`
	Cards      []SendCard      `json:"cards,omitempty"`
}

// card
// card_index is zero-based and required: no omitempty, or the first card loses it
type SendCard struct {
	CardIndex  int                    `json:"card_index"`
	Components []SendComponentInCards `json:"components,omitempty"`
}

// component - without cards
type SendComponentInCards struct {
	Type       string          `json:"type,omitempty"`
	SubType    string          `json:"sub_type,omitempty"`
	Index      any             `json:"index,omitempty"` // string or int
	Parameters []SendParameter `json:"parameters,omitempty"`
}

// parameter type component -- used in both template and regular messages
// pointer to struct to avoid empty struct in JSON
type SendParameter struct {
	Type                   string                         `json:"type,omitempty"`
	ParameterName          string                         `json:"parameter_name,omitempty"`
	Text                   string                         `json:"text,omitempty"`
	Audio                  *SendMedia                     `json:"audio,omitempty"`
	Document               *SendMedia                     `json:"document,omitempty"`
	Image                  *SendMedia                     `json:"image,omitempty"`
	Video                  *SendMedia                     `json:"video,omitempty"`
	Sticker                *SendMedia                     `json:"sticker,omitempty"`
	Currency               *SendCurrency                  `json:"currency,omitempty"`
	DateTime               *SendDateTime                  `json:"date_time,omitempty"`
	CouponCode             string                         `json:"coupon_code,omitempty"`
	Location               *SendLocation                  `json:"location,omitempty"`
	Action                 *SendAction                    `json:"action,omitempty"`
	Payload                string                         `json:"payload,omitempty"`
	Product                *SendParameterProduct          `json:"product,omitempty"`
	LimitedTimeOffer       *SendParameterLimitedTimeOffer `json:"limited_time_offer,omitempty"`
	TapTargetConfiguration []SendTapTarget                `json:"tap_target_configuration,omitempty"`
	OrderStatus            json.RawMessage                `json:"order_status,omitempty"` // payments
}

// title shown in place of the url of a template
type SendTapTarget struct {
	URL   string `json:"url,omitempty"`
	Title string `json:"title,omitempty"`
}
type SendParameterProduct struct {
	ProductRetailerID string `json:"product_retailer_id,omitempty"`
	CatalogID         string `json:"catalog_id,omitempty"`
}
type SendParameterLimitedTimeOffer struct {
	ExpirationTimeMS int64 `json:"expiration_time_ms,omitempty"`
}

// language
type SendLanguage struct {
	Policy string `json:"policy,omitempty"`
	Code   string `json:"code,omitempty"`
}

// currency
type SendCurrency struct {
	FallbackValue string `json:"fallback_value,omitempty"`
	Code          string `json:"code,omitempty"`
	Amount1000    int    `json:"amount_1000,omitempty"`
}

// date_time
type SendDateTime struct {
	FallbackValue string `json:"fallback_value,omitempty"`
	Year          string `json:"year,omitempty"`
	Month         string `json:"month,omitempty"`
	DayOfMonth    string `json:"day_of_month,omitempty"`
	DayOfWeek     string `json:"day_of_week,omitempty"`
	Hour          string `json:"hour,omitempty"`
	Minute        string `json:"minute,omitempty"`
	Calendar      string `json:"calendar,omitempty"`
}

/*
 *
 * regular
 *
 */

// main type to send a regular message via the whatsapp cloud API
type SendRegular struct {
	SendBase
	ReplyContext *SendReplyContext `json:"context,omitempty"`
	Text         *SendText         `json:"text,omitempty"`
	Image        *SendMedia        `json:"image,omitempty"`
	Audio        *SendMedia        `json:"audio,omitempty"`
	Video        *SendMedia        `json:"video,omitempty"`
	Document     *SendMedia        `json:"document,omitempty"`
	Contacts     []SendContacts    `json:"contacts,omitempty"`
	Location     *SendLocation     `json:"location,omitempty"`
	Reaction     *SendReaction     `json:"reaction,omitempty"`
	Sticker      *SendMedia        `json:"sticker,omitempty"`
	Interactive  *SendInteractive  `json:"interactive,omitempty"`
}

// interactive
type SendInteractive struct {
	Type   string      `json:"type,omitempty"`
	Header *SendHeader `json:"header,omitempty"`
	Body   *SendBody   `json:"body,omitempty"`
	Footer *SendFooter `json:"footer,omitempty"`
	Action *SendAction `json:"action,omitempty"`
}

/*
 * header, body, footer
 * pointer to struct to avoid empty struct in JSON
 * caption not applicable for image object
 * caption not applicable for video object
 * caption and filename not applicable for document object
 */
type SendHeader struct {
	Type     string        `json:"type,omitempty"`
	Text     string        `json:"text,omitempty"`
	Image    *SendMedia    `json:"image,omitempty"`
	Video    *SendMedia    `json:"video,omitempty"`
	Document *SendMedia    `json:"document,omitempty"`
	Location *SendLocation `json:"location,omitempty"`
	SubText  string        `json:"sub_text,omitempty"`
	// TODO:
	// SubText: Text for the header. Formatting allows emojis, but not markdown.
	// Maximum length: 60 characters.
	// See. https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages#interactive-object
}

// body component for regular messages
type SendBody struct {
	Text string `json:"text,omitempty"`
}

// footer component for regular messages
type SendFooter struct {
	Text string `json:"text,omitempty"`
}

// text component for regular messages
type SendText struct {
	PreviewURL bool   `json:"preview_url,omitempty"`
	Body       string `json:"body,omitempty"`
}

/*
 * contacts
 * address type: "home", "work", etc.
 * birthday: "YYYY-MM-DD"
 * email type: "personal", "work", etc.
 * phone: "cell", "mobile", "main", "iPhone", "home", "work", etc.
 * URL: "company", "work", "personal", "Facebook Page", "Instagram", etc.
 */
type SendContacts struct {
	Addresses    []SendContactsAddresses   `json:"addresses,omitempty"`
	Birthday     string                    `json:"birthday,omitempty"`
	Emails       []SendContactsEmail       `json:"emails,omitempty"`
	Name         *SendContactsName         `json:"name,omitempty"`
	Organization *SendContactsOrganization `json:"org,omitempty"`
	Phones       []SendContactsPhones      `json:"phones,omitempty"`
	URLs         []SendContactsURLs        `json:"urls,omitempty"`
}
type SendContactsAddresses struct {
	Type        string `json:"type,omitempty"`
	Street      string `json:"street,omitempty"`
	City        string `json:"city,omitempty"`
	State       string `json:"state,omitempty"`
	Zip         string `json:"zip,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}
type SendContactsEmail struct {
	Email string `json:"email,omitempty"`
	Type  string `json:"type,omitempty"`
}
type SendContactsName struct {
	FormattedName string `json:"formatted_name,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	MiddleName    string `json:"middle_name,omitempty"`
	Suffix        string `json:"suffix,omitempty"`
	Prefix        string `json:"prefix,omitempty"`
}
type SendContactsOrganization struct {
	Company    string `json:"company,omitempty"`
	Department string `json:"department,omitempty"`
	Title      string `json:"title,omitempty"`
}
type SendContactsPhones struct {
	Type       string `json:"type,omitempty"`
	Phone      string `json:"phone,omitempty"`
	WhatsAppID string `json:"wa_id,omitempty"`
}
type SendContactsURLs struct {
	Type string `json:"type,omitempty"`
	URL  string `json:"url,omitempty"`
}

// reaction
// an empty emoji removes the reaction: no omitempty
type SendReaction struct {
	WhatsAppMessageID string `json:"message_id,omitempty"`
	Emoji             string `json:"emoji"`
}

// reply
type SendReplyContext struct {
	WhatsAppMessageID string `json:"message_id,omitempty"`
}

/*
 *
 * common
 *
 */

// base -- top level fields required in every message
// Recipient is a Business-Scoped User ID (BSUID), an alternative to To (a phone
// number); if both are set, To takes precedence, so callers wanting BSUID routing
// must omit To. Not honored for authentication-category templates, which require To.
type SendBase struct {
	MessagingProduct      string `json:"messaging_product"`
	RecipientType         string `json:"recipient_type,omitempty"`
	To                    string `json:"to,omitempty"`
	Recipient             string `json:"recipient,omitempty"`
	RecipientIdentityHash string `json:"recipient_identity_key_hash,omitempty"` // only if the identity change check is enabled
	Type                  string `json:"type"`
}

/*
 * action, action address parameters
 * pointer to struct to avoid empty struct in JSON
 * 'name' only for address messages valid in the SG and IN countries
 * 'country', 'values', 'validation_errors', 'saved_addresses'
 * only for address messages valid in the SG and IN countries
 * 'buttons' required for reply button
 */
type SendAction struct {
	Name                       string                `json:"name,omitempty"`
	Button                     string                `json:"button,omitempty"`
	CatalogID                  string                `json:"catalog_id,omitempty"`
	ProductRetailerID          string                `json:"product_retailer_id,omitempty"`
	ThumbnailProductRetailerID string                `json:"thumbnail_product_retailer_id,omitempty"`
	Parameters                 *SendActionParameters `json:"parameters,omitempty"`
	Buttons                    []SendActionButtons   `json:"buttons,omitempty"`
	Sections                   []SendSection         `json:"sections,omitempty"`
	Cards                      []SendInteractiveCard `json:"cards,omitempty"`
	FlowToken                  string                `json:"flow_token,omitempty"`       // template flow button
	FlowActionData             json.RawMessage       `json:"flow_action_data,omitempty"` // template flow button
	OrderDetails               json.RawMessage       `json:"order_details,omitempty"`    // payments
	PaymentRequest             json.RawMessage       `json:"payment_request,omitempty"`  // payments
}
type SendInteractiveCard struct {
	CardIndex int         `json:"card_index"`
	Type      string      `json:"type,omitempty"`
	Header    *SendHeader `json:"header,omitempty"`
	Body      *SendBody   `json:"body,omitempty"`
	Action    *SendAction `json:"action,omitempty"`
}

type SendActionParameters struct {
	Country                    string                               `json:"country,omitempty"`
	Values                     *SendActionAddressParameters         `json:"values,omitempty"`
	ValidationErrors           *SendActionAddressParameters         `json:"validation_errors,omitempty"`
	URL                        string                               `json:"url,omitempty"`
	DisplayText                string                               `json:"display_text,omitempty"`
	ThumbnailProductRetailerID string                               `json:"thumbnail_product_retailer_id,omitempty"`
	SavedAddresses             []SendActionParametersSavedAddresses `json:"saved_addresses,omitempty"`
	// flow messages
	FlowMessageVersion string          `json:"flow_message_version,omitempty"`
	FlowToken          string          `json:"flow_token,omitempty"`
	FlowID             string          `json:"flow_id,omitempty"`
	FlowName           string          `json:"flow_name,omitempty"`
	FlowCTA            string          `json:"flow_cta,omitempty"`
	FlowAction         string          `json:"flow_action,omitempty"`
	FlowActionPayload  json.RawMessage `json:"flow_action_payload,omitempty"`
	Mode               string          `json:"mode,omitempty"`
}
type SendActionParametersSavedAddresses struct {
	ID    string                       `json:"id,omitempty"`
	Value *SendActionAddressParameters `json:"value,omitempty"`
}
type SendActionButtons struct {
	Type       string                  `json:"type,omitempty"`
	Reply      *SendActionButtonsReply `json:"reply,omitempty"`
	QuickReply *SendActionButtonsReply `json:"quick_reply,omitempty"` // carousel cards
}
type SendActionButtonsReply struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}
type SendActionAddressParameters struct {
	Name         string `json:"name,omitempty"`          // IN, SG
	PhoneNumber  string `json:"phone_number,omitempty"`  // IN, SG
	INPinCode    string `json:"in_pin_code,omitempty"`   // IN
	SGPostCode   string `json:"sg_post_code,omitempty"`  // SG
	HouseNumber  string `json:"house_number,omitempty"`  // IN
	FloorNumber  string `json:"floor_number,omitempty"`  // IN
	TowerNumber  string `json:"tower_number,omitempty"`  // IN
	BuildingName string `json:"building_name,omitempty"` // IN
	Address      string `json:"address,omitempty"`       // IN, SG
	LandmarkArea string `json:"landmark_area,omitempty"` // IN
	UnitNumber   string `json:"unit_number,omitempty"`   // SG
	City         string `json:"city,omitempty"`          // IN, SG
	State        string `json:"state,omitempty"`         // IN
}

// section
// 'rows' required for list messages
// 'product_items' required for multi-product messages
type SendSection struct {
	Title        string             `json:"title,omitempty"`
	Rows         []SendSectionRows  `json:"rows,omitempty"`
	ProductItems []SendProductItems `json:"product_items,omitempty"`
}
type SendSectionRows struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}
type SendProductItems struct {
	ProductRetailerID string `json:"product_retailer_id,omitempty"`
}

/*
 * media: audio, document, image, sticker, video
 * audio does not have caption or filename
 * voice is for audio only: true sends it as a voice note
 * image does not have filename
 * video does not have filename
 * sticker does not have caption or filename
 */
type SendMedia struct {
	ID       string `json:"id,omitempty"`
	Link     string `json:"link,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
	Voice    bool   `json:"voice,omitempty"`
	Size     int    `json:"-"`
}

// location
type SendLocation struct {
	Latitude  string `json:"latitude,omitempty"`
	Longitude string `json:"longitude,omitempty"`
	Name      string `json:"name,omitempty"`
	Address   string `json:"address,omitempty"`
}

/*
 *
 * response
 *
 */

/*
 * no need to have 'omitempty' as it applies only to json marshalling
 * pointer to a slice of structs as we want to be able to check if it is nil
 * (if not pointer, the Contacts will be an empty slice
 * if it is not present in the response)
 */

// combined response type for all message sending requests
type SendResponse struct {
	SendResponseSuccess
	Error *SendResponseError `json:"error,omitempty"`
}

// response object on success
type SendResponseSuccess struct {
	MessagingProduct string                        `json:"messaging_product"`
	Contacts         []SendResponseSuccessContacts `json:"contacts"`
	Messages         []SendResponseSuccessMessages `json:"messages"`
}
type SendResponseSuccessContacts struct {
	Input        string `json:"input"`
	UserID       string `json:"user_id"`        // BSUID
	ParentUserID string `json:"parent_user_id"` // parent BSUID, only if enabled
	WhatsAppID   string `json:"wa_id"`
}
type SendResponseSuccessMessages struct {
	ID            string `json:"id"`
	MessageStatus string `json:"message_status"`
}

// error response
type SendResponseError struct {
	Message   string                 `json:"message"`
	Type      string                 `json:"type"`
	Code      int                    `json:"code"`
	ErrorData *SendResponseErrorData `json:"error_data"`
	FBtraceID string                 `json:"fbtrace_id"`
}
type SendResponseErrorData struct {
	MessagingProduct string `json:"messaging_product"`
	Details          string `json:"details"`
}
