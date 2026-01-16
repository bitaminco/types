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

/*
 *
 * template
 *
 */

// main type to send a template message via the whatsapp cloud API
type SendTemplate struct {
	SendBase
	Template *SendTemplateObject `json:"template"`
}

// template sub-component
type SendTemplateObject struct {
	Name       string                   `json:"name"`
	Category   string                   `json:"category"`
	Language   *SendLanguage            `json:"language"`
	Components []SendComponentWithCards `json:"components"`
}

// component - with cards
type SendComponentWithCards struct {
	Type       string          `json:"type"`
	SubType    string          `json:"sub_type"`
	Index      any             `json:"index"` // string or int
	Parameters []SendParameter `json:"parameters"`
	Cards      []SendCard      `json:"cards"`
}

// card
type SendCard struct {
	CardIndex  int                    `json:"card_index"`
	Components []SendComponentInCards `json:"components"`
}

// component - without cards
type SendComponentInCards struct {
	Type       string          `json:"type"`
	SubType    string          `json:"sub_type"`
	Index      any             `json:"index"` // string or int
	Parameters []SendParameter `json:"parameters"`
}

// parameter type component -- used in both template and regular messages
// pointer to struct to avoid empty struct in JSON
type SendParameter struct {
	Type             string                         `json:"type"`
	ParameterName    string                         `json:"parameter_name"`
	Text             string                         `json:"text"`
	Audio            *SendMedia                     `json:"audio"`
	Document         *SendMedia                     `json:"document"`
	Image            *SendMedia                     `json:"image"`
	Video            *SendMedia                     `json:"video"`
	Sticker          *SendMedia                     `json:"sticker"`
	Currency         *SendCurrency                  `json:"currency"`
	DateTime         *SendDateTime                  `json:"date_time"`
	CouponCode       string                         `json:"coupon_code"`
	Location         *SendLocation                  `json:"location"`
	Action           *SendAction                    `json:"action"`
	Payload          string                         `json:"payload"`
	Product          *SendParameterProduct          `json:"product"`
	LimitedTimeOffer *SendParameterLimitedTimeOffer `json:"limited_time_offer"`
}
type SendParameterProduct struct {
	ProductRetailerID string `json:"product_retailer_id"`
	CatalogID         string `json:"catalog_id"`
}
type SendParameterLimitedTimeOffer struct {
	ExpirationTimeMS int64 `json:"expiration_time_ms"`
}

// language
type SendLanguage struct {
	Policy string `json:"policy"`
	Code   string `json:"code"`
}

// currency
type SendCurrency struct {
	FallbackValue string `json:"fallback_value"`
	Code          string `json:"code"`
	Amount1000    int    `json:"amount_1000"`
}

// date_time
type SendDateTime struct {
	FallbackValue string `json:"fallback_value"`
	Year          string `json:"year"`
	Month         string `json:"month"`
	DayOfMonth    string `json:"day_of_month"`
	DayOfWeek     string `json:"day_of_week"`
	Hour          string `json:"hour"`
	Minute        string `json:"minute"`
	Calendar      string `json:"calendar"`
}

/*
 *
 * regular
 *
 */

// main type to send a regular message via the whatsapp cloud API
type SendRegular struct {
	SendBase
	ReplyContext *SendReplyContext `json:"context"`
	Text         *SendText         `json:"text"`
	Image        *SendMedia        `json:"image"`
	Audio        *SendMedia        `json:"audio"`
	Video        *SendMedia        `json:"video"`
	Document     *SendMedia        `json:"document"`
	Contacts     []SendContacts    `json:"contacts"`
	Location     *SendLocation     `json:"location"`
	Reaction     *SendReaction     `json:"reaction"`
	Sticker      *SendMedia        `json:"sticker"`
	Interactive  *SendInteractive  `json:"interactive"`
}

// interactive
type SendInteractive struct {
	Type   string      `json:"type"`
	Header *SendHeader `json:"header"`
	Body   *SendBody   `json:"body"`
	Footer *SendFooter `json:"footer"`
	Action *SendAction `json:"action"`
}

/*
 * header, body, footer
 * pointer to struct to avoid empty struct in JSON
 * caption not applicable for image object
 * caption not applicable for video object
 * caption and filename not applicable for document object
 */
type SendHeader struct {
	Type     string        `json:"type"`
	Text     string        `json:"text"`
	Image    *SendMedia    `json:"image"`
	Video    *SendMedia    `json:"video"`
	Document *SendMedia    `json:"document"`
	Location *SendLocation `json:"location"`
	SubText  string        `json:"sub_text"`
	// TODO:
	// SubText: Text for the header. Formatting allows emojis, but not markdown.
	// Maximum length: 60 characters.
	// See. https://developers.facebook.com/docs/whatsapp/cloud-api/reference/messages#interactive-object
}

// body component for regular messages
type SendBody struct {
	Text string `json:"text"`
}

// footer component for regular messages
type SendFooter struct {
	Text string `json:"text"`
}

// text component for regular messages
type SendText struct {
	PreviewURL bool   `json:"preview_url"`
	Body       string `json:"body"`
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
	Addresses    []SendContactsAddresses   `json:"addresses"`
	Birthday     string                    `json:"birthday"`
	Emails       []SendContactsEmail       `json:"emails"`
	Name         *SendContactsName         `json:"name"`
	Organization *SendContactsOrganization `json:"org"`
	Phones       []SendContactsPhones      `json:"phones"`
	URLs         []SendContactsURLs        `json:"urls"`
}
type SendContactsAddresses struct {
	Type        string `json:"type"`
	Street      string `json:"street"`
	City        string `json:"city"`
	State       string `json:"state"`
	Zip         string `json:"zip"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
}
type SendContactsEmail struct {
	Email string `json:"email"`
	Type  string `json:"type"`
}
type SendContactsName struct {
	FormattedName string `json:"formatted_name"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	MiddleName    string `json:"middle_name"`
	Suffix        string `json:"suffix"`
	Prefix        string `json:"prefix"`
}
type SendContactsOrganization struct {
	Company    string `json:"company"`
	Department string `json:"department"`
	Title      string `json:"title"`
}
type SendContactsPhones struct {
	Type       string `json:"type"`
	Phone      string `json:"phone"`
	WhatsAppID string `json:"wa_id"`
}
type SendContactsURLs struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// reaction
type SendReaction struct {
	WhatsAppMessageID string `json:"message_id"`
	Emoji             string `json:"emoji"`
}

// reply
type SendReplyContext struct {
	WhatsAppMessageID string `json:"message_id"`
}

/*
 *
 * common
 *
 */

// base -- top level fields required in every message
type SendBase struct {
	MessagingProduct string `json:"messaging_product"`
	RecipientType    string `json:"recipient_type"`
	To               string `json:"to"`
	Type             string `json:"type"`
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
	Name                       string                `json:"name"`
	Button                     string                `json:"button"`
	CatalogID                  string                `json:"catalog_id"`
	ProductRetailerID          string                `json:"product_retailer_id"`
	ThumbnailProductRetailerID string                `json:"thumbnail_product_retailer_id"`
	Parameters                 *SendActionParameters `json:"parameters"`
	Buttons                    []SendActionButtons   `json:"buttons"`
	Sections                   []SendSection         `json:"sections"`
	Cards                      []SendInteractiveCard `json:"cards"`
}
type SendInteractiveCard struct {
	CardIndex int         `json:"card_index"`
	Type      string      `json:"type"`
	Header    *SendHeader `json:"header"`
	Body      *SendBody   `json:"body"`
	Action    *SendAction `json:"action"`
}

type SendActionParameters struct {
	Country                    string                               `json:"country"`
	Values                     *SendActionAddressParameters         `json:"values"`
	ValidationErrors           *SendActionAddressParameters         `json:"validation_errors"`
	URL                        string                               `json:"url"`
	DisplayText                string                               `json:"display_text"`
	ThumbnailProductRetailerID string                               `json:"thumbnail_product_retailer_id"`
	SavedAddresses             []SendActionParametersSavedAddresses `json:"saved_addresses"`
}
type SendActionParametersSavedAddresses struct {
	ID    string                       `json:"id"`
	Value *SendActionAddressParameters `json:"value"`
}
type SendActionButtons struct {
	Type  string                  `json:"type"`
	Reply *SendActionButtonsReply `json:"reply"`
}
type SendActionButtonsReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
type SendActionAddressParameters struct {
	Name         string `json:"name"`          // IN, SG
	PhoneNumber  string `json:"phone_number"`  // IN, SG
	INPinCode    string `json:"in_pin_code"`   // IN
	SGPostCode   string `json:"sg_post_code"`  // SG
	HouseNumber  string `json:"house_number"`  // IN
	FloorNumber  string `json:"floor_number"`  // IN
	TowerNumber  string `json:"tower_number"`  // IN
	BuildingName string `json:"building_name"` // IN
	Address      string `json:"address"`       // IN, SG
	LandmarkArea string `json:"landmark_area"` // IN
	UnitNumber   string `json:"unit_number"`   // SG
	City         string `json:"city"`          // IN, SG
	State        string `json:"state"`         // IN
}

// section
// 'rows' required for list messages
// 'product_items' required for multi-product messages
type SendSection struct {
	Title        string             `json:"title"`
	Rows         []SendSectionRows  `json:"rows"`
	ProductItems []SendProductItems `json:"product_items"`
}
type SendSectionRows struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
type SendProductItems struct {
	ProductRetailerID string `json:"product_retailer_id"`
}

/*
 * media: audio, document, image, sticker, video
 * audio does not have caption or filename
 * image does not have filename
 * video does not have filename
 * sticker does not have caption or filename
 */
type SendMedia struct {
	ID       string `json:"id"`
	Link     string `json:"link"`
	Caption  string `json:"caption"`
	Filename string `json:"filename"`
	Size     int    `json:"-"`
}

// location
type SendLocation struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Name      string `json:"name"`
	Address   string `json:"address"`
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
	Error *SendResponseError `json:"error"`
}

// response object on success
type SendResponseSuccess struct {
	MessagingProduct string                        `json:"messaging_product"`
	Contacts         []SendResponseSuccessContacts `json:"contacts"`
	Messages         []SendResponseSuccessMessages `json:"messages"`
}
type SendResponseSuccessContacts struct {
	Input      string `json:"input"`
	WhatsAppID string `json:"wa_id"`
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
