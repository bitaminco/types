/*
 * no need to have 'omitempty' as it applies only to json marshalling
 * not making use of pointers to check for nil values
 * as pointer management is less efficient
 */
package components

import "encoding/json"

// value - metadata
type WHValueMetadata struct {
	WhatsAppDisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID              string `json:"phone_number_id"`
}

// value - contact
type WHValueContact struct {
	CustomerWhatsAppID string                 `json:"wa_id"`
	UserID             string                 `json:"user_id"`        // BSUID
	ParentUserID       string                 `json:"parent_user_id"` // parent BSUID, only if enabled
	IdentityHash       string                 `json:"identity_key_hash"`
	Profile            *WHValueContactProfile `json:"profile"`
}
type WHValueContactProfile struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

// value - error
type WHValueError struct {
	Code      int               `json:"code"`
	Title     string            `json:"title"`
	Message   string            `json:"message"`
	Href      string            `json:"href"`
	ErrorData *WHValueErrorData `json:"error_data"`
}
type WHValueErrorData struct {
	Details string `json:"details"`
}

/*
 * value - status
 * the statuses object is nested within the value object
 * and is triggered when a message is sent or delivered
 * to a customer or the customer reads the delivered message
 * sent by a business that is subscribed to the webhooks
 */
type WHValueStatus struct {
	WhatsAppMessageID     string                     `json:"id"`
	CustomerWhatsAppID    string                     `json:"recipient_id"`
	RecipientUserID       string                     `json:"recipient_user_id"`
	RecipientParentUserID string                     `json:"recipient_parent_user_id"`
	BizOpaqueCallbackData string                     `json:"biz_opaque_callback_data"`
	Status                string                     `json:"status"`
	Timestamp             string                     `json:"timestamp"`
	Conversation          *WHValueStatusConversation `json:"conversation"`
	Pricing               *WHValueStatusPricing      `json:"pricing"`
	Errors                []WHValueStatusErrors      `json:"errors"`
	Type                  string                     `json:"type"` // "call" on field calls
	RecipientIdentityHash string                     `json:"recipient_identity_key_hash"`
	TemplateID            string                     `json:"template_id"` // direct send
	Context               *WHValueStatusContext      `json:"context"`
	Payment               json.RawMessage            `json:"payment"` // type payment
}

// campaign of an optimized marketing template
type WHValueStatusContext struct {
	MessageTemplateID string `json:"message_template_id"`
	CampaignID        string `json:"campaign_id"`
	AdSetID           string `json:"adset_id"`
	AdID              string `json:"ad_id"`
}
type WHValueStatusConversation struct {
	ID                  string                           `json:"id"`
	ExpirationTimestamp string                           `json:"expiration_timestamp"`
	Origin              *WHValueStatusConversationOrigin `json:"origin"`
}
type WHValueStatusConversationOrigin struct {
	Type string `json:"type"`
}
type WHValueStatusPricing struct {
	Billable     bool   `json:"billable"`
	Category     string `json:"category"`
	PricingModel string `json:"pricing_model"`
	Type         string `json:"type"`
	Subtype      string `json:"subtype"`
}
type WHValueStatusErrors struct {
	Code      int                      `json:"code"`
	Title     string                   `json:"title"`
	Message   string                   `json:"message"`
	ErrorData *WHValueStatusErrorsData `json:"error_data"`
	Href      string                   `json:"href"`
}
type WHValueStatusErrorsData struct {
	Details string `json:"details"`
}

// value - message
type WHValueMessageBase struct {
	WhatsAppMessageID string `json:"id"`
	Type              string `json:"type"`
	From              string `json:"from"`
	FromUserID        string `json:"from_user_id"`        // BSUID
	FromParentUserID  string `json:"from_parent_user_id"` // parent BSUID, only if enabled
	To                string `json:"to"`                  // empty when the customer's phone is hidden
	ToUserID          string `json:"to_user_id"`          // BSUID, on echoes
	ToParentUserID    string `json:"to_parent_user_id"`   // parent BSUID, only if enabled
	Timestamp         string `json:"timestamp"`
	GroupID           string `json:"group_id"`
}

/*
 * value - message - context
 * only included when a user replies or interacts with messages
 * example: included if the user tapped a button on the product
 * details page to send you the message
 */
type WHValueMessageContext struct {
	Forwarded           bool                                  `json:"forwarded"`
	FrequentlyForwarded bool                                  `json:"frequently_forwarded"`
	From                string                                `json:"from"`
	WhatsAppMessageID   string                                `json:"id"`
	ReferredProduct     *WHValueMessageContextReferredProduct `json:"referred_product"`
}
type WHValueMessageContextReferredProduct struct {
	CatalogID         string `json:"catalog_id"`
	ProductRetailerID string `json:"product_retailer_id"`
}

// value - message - text
type WHValueMessageText struct {
	Body string `json:"body"`
}

// value - message - image
type WHValueMessageImage struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	Caption  string `json:"caption"`
	URL      string `json:"url"`
}

// value - message - audio
type WHValueMessageAudio struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	URL      string `json:"url"`
	Voice    bool   `json:"voice"`
}

// value - message - video
type WHValueMessageVideo struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	Caption  string `json:"caption"`
	URL      string `json:"url"`
}

// value - message - document
type WHValueMessageDocument struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
	Caption  string `json:"caption"`
	URL      string `json:"url"`
}

// value - message - sticker
type WHValueMessageSticker struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	SHA256   string `json:"sha256"`
	Animated bool   `json:"animated"`
	URL      string `json:"url"`
}

// value - message - location
type WHValueMessageLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	URL       string  `json:"url"`
}

// value - message - button
type WHValueMessageButton struct {
	Text    string `json:"text"`
	Payload string `json:"payload"`
}

// value - message - interactive
type WHValueMessageInteractive struct {
	Type                string                                `json:"type"`
	ButtonReply         *WHValueMessageInteractiveButtonReply `json:"button_reply"`
	ListReply           *WHValueMessageInteractiveListReply   `json:"list_reply"`
	NFMReply            *WHValueMessageInteractiveNFMReply    `json:"nfm_reply"`
	CallPermissionReply json.RawMessage                       `json:"call_permission_reply"`
	Product             json.RawMessage                       `json:"product"`
	PaymentMethod       json.RawMessage                       `json:"payment_method"`
}
type WHValueMessageInteractiveButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
type WHValueMessageInteractiveListReply struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
type WHValueMessageInteractiveNFMReply struct {
	Name         string `json:"name"`
	ResponseJSON string `json:"response_json"`
	Body         string `json:"body"`
}

// value - message - contact
type WHValueMessageContact struct {
	Addresses []WHValueMessageContactAddresses `json:"addresses"`
	Birthday  string                           `json:"birthday"`
	Emails    []WHValueMessageContactEmails    `json:"emails"`
	Name      *WHValueMessageContactName       `json:"name"`
	Org       *WHValueMessageContactOrg        `json:"org"`
	Phones    []WHValueMessageContactPhones    `json:"phones"`
	URLs      []WHValueMessageContactURLs      `json:"urls"`
	Vcard     string                           `json:"vcard"`
	Origin    string                           `json:"origin"`
}
type WHValueMessageContactAddresses struct {
	CountryCode string `json:"country_code"`
	Country     string `json:"country"`
	State       string `json:"state"`
	City        string `json:"city"`
	Street      string `json:"street"`
	Type        string `json:"type"`
	Zip         string `json:"zip"`
}
type WHValueMessageContactEmails struct {
	Email string `json:"email"`
	Type  string `json:"type"`
}
type WHValueMessageContactName struct {
	FormattedName string `json:"formatted_name"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	MiddleName    string `json:"middle_name"`
	Suffix        string `json:"suffix"`
	Prefix        string `json:"prefix"`
}
type WHValueMessageContactOrg struct {
	Company    string `json:"company"`
	Department string `json:"department"`
	Title      string `json:"title"`
}
type WHValueMessageContactPhones struct {
	Type       string `json:"type"`
	WhatsAppID string `json:"wa_id"`
	Phone      string `json:"phone"`
}
type WHValueMessageContactURLs struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// value - message - order
// when a customer has placed an order
type WHValueMessageOrder struct {
	CatalogID    string                            `json:"catalog_id"`
	Text         string                            `json:"text"`
	ProductItems []WHValueMessageOrderProductItems `json:"product_items"`
}
type WHValueMessageOrderProductItems struct {
	ProductRetailerID string  `json:"product_retailer_id"`
	Currency          string  `json:"currency"`
	ItemPrice         float64 `json:"item_price"`
	Quantity          int     `json:"quantity"`
}

// value - message - revoke
// when a user revokes a previously sent message
type WHValueMessageRevoke struct {
	OriginalMessageID string `json:"original_message_id"`
}

/*
 * value - message - referral
 * when a customer clicks an ad that redirects to WhatsApp
 * source_id: Meta ID for the ad / post
 * source_type: type of ad that redirected to WhatsApp ("ad" / "post")
 * source_url: URL of the ad / post
 * headline: headline used in the ad / post
 * body: body of the ad / post
 * media_type: image / video present in the ad / post
 * image_url: URL of the image
 * video_url: URL of the video
 * thumbnail_url: URL of the thumbnail when the media type is a video
 * ctwa_clid: ID of the ad that redirected to WhatsApp
 */
type WHValueMessageReferral struct {
	SourceID       string                                `json:"source_id"`
	SourceType     string                                `json:"source_type"`
	SourceURL      string                                `json:"source_url"`
	Headline       string                                `json:"headline"`
	Body           string                                `json:"body"`
	MediaType      string                                `json:"media_type"`
	ImageURL       string                                `json:"image_url"`
	VideoURL       string                                `json:"video_url"`
	ThumbnailURL   string                                `json:"thumbnail_url"`
	CTWACLID       string                                `json:"ctwa_clid"`
	Ref            string                                `json:"ref"`
	WelcomeMessage *WHValueMessageReferralWelcomeMessage `json:"welcome_message"`
}
type WHValueMessageReferralWelcomeMessage struct {
	Text string `json:"text"`
}

// value - message - reaction
type WHValueMessageReaction struct {
	WhatsAppMessageID string `json:"message_id"`
	Emoji             string `json:"emoji"`
}

// value - message - identity
// webhook triggered when a customer's phone number or profile
// information has been updated
type WHValueMessageIdentity struct {
	Acknowledged     bool   `json:"acknowledged"`
	CreatedTimestamp string `json:"created_timestamp"`
	Hash             string `json:"hash"`
}

// value - message - system
// when messages type is set to system, a customer has updated
// their phone number or profile information, this object
// is included in the messages object
type WHValueMessageSystem struct {
	Type                 string `json:"type"`
	WhatsAppID           string `json:"wa_id"`
	NewWhatsAppID        string `json:"new_wa_id"`
	UserID               string `json:"user_id"`                 // new BSUID on type user_changed_user_id
	ParentUserID         string `json:"parent_user_id"`          // new parent BSUID on type user_changed_user_id
	PreviousUserID       string `json:"previous_user_id"`        // old BSUID on type user_changed_user_id
	PreviousParentUserID string `json:"previous_parent_user_id"` // old parent BSUID on type user_changed_user_id
	Identity             string `json:"identity"`
	Body                 string `json:"body"`
	Customer             string `json:"customer"`
}

// value - user id update
// field user_id_update: a user's BSUID changed
type WHValueUserIDUpdate struct {
	WhatsAppID   string                     `json:"wa_id"`
	Detail       string                     `json:"detail"`
	UserID       *WHValueUserIDUpdateChange `json:"user_id"`
	ParentUserID *WHValueUserIDUpdateChange `json:"parent_user_id"`
	Timestamp    string                     `json:"timestamp"`
}
type WHValueUserIDUpdateChange struct {
	Previous string `json:"previous"`
	Current  string `json:"current"`
}

// value - errors
type WHValueMessageError struct {
	Code      int                      `json:"code"`
	Title     string                   `json:"title"`
	Message   string                   `json:"message"`
	Details   string                   `json:"details"`
	ErrorData *WHValueMessageErrorData `json:"error_data"`
	Href      string                   `json:"href"`
}
type WHValueMessageErrorData struct {
	Details string `json:"details"`
}

/*
 * template updates
 */
// template disable info
// only included if template disabled
type WHValueTemplateDisableInfo struct {
	DisableDate json.RawMessage `json:"disable_date"` // documented as both a string and a number
}

// template other info
// only included if template locked or unlocked, or its campaign delivery changed
type WHValueTemplateOtherInfo struct {
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	State               string   `json:"state"`
	DeliverySubstatuses []string `json:"delivery_substatuses"`
}

// template rejection info
// only included if template rejected with INVALID_FORMAT reason
type WHValueTemplateRejectionInfo struct {
	Reason         string `json:"reason"`
	Recommendation string `json:"recommendation"`
}

// value - message - unsupported
// when a message type is not supported by the API
type WHValueMessageUnsupported struct {
	Type string `json:"type"`
}
