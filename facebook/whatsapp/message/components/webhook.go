/*
 * no need to have 'omitempty' as it applies only to json marshalling
 * not making use of pointers to check for nil values
 * as pointer management is less efficient
 */
package components

// value - metadata
type WHValueMetadata struct {
	WhatsAppDisplayPhoneNumber string `json:"display_phone_number,omitempty"`
	PhoneNumberID              string `json:"phone_number_id,omitempty"`
}

// value - contact
type WHValueContact struct {
	CustomerWhatsAppID string                 `json:"wa_id,omitempty"`
	UserID             string                 `json:"user_id,omitempty"`
	IdentityHash       string                 `json:"identity_key_hash,omitempty"`
	Profile            *WHValueContactProfile `json:"profile,omitempty"`
}
type WHValueContactProfile struct {
	Name string `json:"name,omitempty"`
}

// value - error
type WHValueError struct {
	Code      int               `json:"code,omitempty"`
	Title     string            `json:"title,omitempty"`
	Message   string            `json:"message,omitempty"`
	ErrorData *WHValueErrorData `json:"error_data,omitempty"`
}
type WHValueErrorData struct {
	Details string `json:"details,omitempty"`
}

/*
 * value - status
 * the statuses object is nested within the value object
 * and is triggered when a message is sent or delivered
 * to a customer or the customer reads the delivered message
 * sent by a business that is subscribed to the webhooks
 */
type WHValueStatus struct {
	WhatsAppMessageID     string                     `json:"id,omitempty"`
	CustomerWhatsAppID    string                     `json:"recipient_id,omitempty"`
	BizOpaqueCallbackData string                     `json:"biz_opaque_callback_data,omitempty"`
	Status                string                     `json:"status,omitempty"`
	Timestamp             string                     `json:"timestamp,omitempty"`
	Conversation          *WHValueStatusConversation `json:"conversation,omitempty"`
	Pricing               *WHValueStatusPricing      `json:"pricing,omitempty"`
	Errors                []WHValueStatusErrors      `json:"errors,omitempty"`
}
type WHValueStatusConversation struct {
	ID                  string                           `json:"id,omitempty"`
	ExpirationTimestamp string                           `json:"expiration_timestamp,omitempty"`
	Origin              *WHValueStatusConversationOrigin `json:"origin,omitempty"`
}
type WHValueStatusConversationOrigin struct {
	Type string `json:"type,omitempty"`
}
type WHValueStatusPricing struct {
	Billable     bool   `json:"billable,omitempty"`
	Category     string `json:"category,omitempty"`
	PricingModel string `json:"pricing_model,omitempty"`
	Type         string `json:"type,omitempty"`
}
type WHValueStatusErrors struct {
	Code      int                      `json:"code,omitempty"`
	Title     string                   `json:"title,omitempty"`
	Message   string                   `json:"message,omitempty"`
	ErrorData *WHValueStatusErrorsData `json:"error_data,omitempty"`
	Href      string                   `json:"href,omitempty"`
}
type WHValueStatusErrorsData struct {
	Details string `json:"details,omitempty"`
}

// value - message
type WHValueMessageBase struct {
	WhatsAppMessageID string `json:"id,omitempty"`
	Type              string `json:"type,omitempty"`
	From              string `json:"from,omitempty"`
	Timestamp         string `json:"timestamp,omitempty"`
	GroupID           string `json:"group_id,omitempty"`
}

/*
 * value - message - context
 * only included when a user replies or interacts with messages
 * example: included if the user tapped a button on the product
 * details page to send you the message
 */
type WHValueMessageContext struct {
	Forwarded           bool                                  `json:"forwarded,omitempty"`
	FrequentlyForwarded bool                                  `json:"frequently_forwarded,omitempty"`
	From                string                                `json:"from,omitempty"`
	WhatsAppMessageID   string                                `json:"id,omitempty"`
	ReferredProduct     *WHValueMessageContextReferredProduct `json:"referred_product,omitempty"`
}
type WHValueMessageContextReferredProduct struct {
	CatalogID         string `json:"catalog_id,omitempty"`
	ProductRetailerID string `json:"product_retailer_id,omitempty"`
}

// value - message - text
type WHValueMessageText struct {
	Body string `json:"body,omitempty"`
}

// value - message - image
type WHValueMessageImage struct {
	ID       string `json:"id,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Caption  string `json:"caption,omitempty"`
	URL      string `json:"url,omitempty"`
}

// value - message - audio
type WHValueMessageAudio struct {
	ID       string `json:"id,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	URL      string `json:"url,omitempty"`
	Voice    bool   `json:"voice,omitempty"`
}

// value - message - video
type WHValueMessageVideo struct {
	ID       string `json:"id,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Caption  string `json:"caption,omitempty"`
	URL      string `json:"url,omitempty"`
}

// value - message - document
type WHValueMessageDocument struct {
	ID       string `json:"id,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Filename string `json:"filename,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Caption  string `json:"caption,omitempty"`
	URL      string `json:"url,omitempty"`
}

// value - message - sticker
type WHValueMessageSticker struct {
	ID       string `json:"id,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	SHA256   string `json:"sha256,omitempty"`
	Animated bool   `json:"animated,omitempty"`
	URL      string `json:"url,omitempty"`
}

// value - message - location
type WHValueMessageLocation struct {
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Name      string  `json:"name,omitempty"`
	Address   string  `json:"address,omitempty"`
	URL       string  `json:"url,omitempty"`
}

// value - message - button
type WHValueMessageButton struct {
	Text    string `json:"text,omitempty"`
	Payload string `json:"payload,omitempty"`
}

// value - message - interactive
type WHValueMessageInteractive struct {
	Type        string                                `json:"type,omitempty"`
	ButtonReply *WHValueMessageInteractiveButtonReply `json:"button_reply,omitempty"`
	ListReply   *WHValueMessageInteractiveListReply   `json:"list_reply,omitempty"`
	NFMReply    *WHValueMessageInteractiveNFMReply    `json:"nfm_reply,omitempty"`
}
type WHValueMessageInteractiveButtonReply struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}
type WHValueMessageInteractiveListReply struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}
type WHValueMessageInteractiveNFMReply struct {
	Name         string `json:"name,omitempty"`
	ResponseJSON string `json:"response_json,omitempty"`
	Body         string `json:"body,omitempty"`
}

// value - message - contact
type WHValueMessageContact struct {
	Addresses []WHValueMessageContactAddresses `json:"addresses,omitempty"`
	Birthday  string                           `json:"birthday,omitempty"`
	Emails    []WHValueMessageContactEmails    `json:"emails,omitempty"`
	Name      *WHValueMessageContactName       `json:"name,omitempty"`
	Org       *WHValueMessageContactOrg        `json:"org,omitempty"`
	Phones    []WHValueMessageContactPhones    `json:"phones,omitempty"`
	URLs      []WHValueMessageContactURLs      `json:"urls,omitempty"`
}
type WHValueMessageContactAddresses struct {
	CountryCode string `json:"country_code,omitempty"`
	Country     string `json:"country,omitempty"`
	State       string `json:"state,omitempty"`
	City        string `json:"city,omitempty"`
	Street      string `json:"street,omitempty"`
	Type        string `json:"type,omitempty"`
	Zip         string `json:"zip,omitempty"`
}
type WHValueMessageContactEmails struct {
	Email string `json:"email,omitempty"`
	Type  string `json:"type,omitempty"`
}
type WHValueMessageContactName struct {
	FormattedName string `json:"formatted_name,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	MiddleName    string `json:"middle_name,omitempty"`
	Suffix        string `json:"suffix,omitempty"`
	Prefix        string `json:"prefix,omitempty"`
}
type WHValueMessageContactOrg struct {
	Company    string `json:"company,omitempty"`
	Department string `json:"department,omitempty"`
	Title      string `json:"title,omitempty"`
}
type WHValueMessageContactPhones struct {
	Type       string `json:"type,omitempty"`
	WhatsAppID string `json:"wa_id,omitempty"`
	Phone      string `json:"phone,omitempty"`
}
type WHValueMessageContactURLs struct {
	Type string `json:"type,omitempty"`
	URL  string `json:"url,omitempty"`
}

// value - message - order
// when a customer has placed an order
type WHValueMessageOrder struct {
	CatalogID    string                            `json:"catalog_id,omitempty"`
	Text         string                            `json:"text,omitempty"`
	ProductItems []WHValueMessageOrderProductItems `json:"product_items,omitempty"`
}
type WHValueMessageOrderProductItems struct {
	ProductRetailerID string `json:"product_retailer_id,omitempty"`
	Quantity          string `json:"quantity,omitempty"`
	ItemPrice         string `json:"item_price,omitempty"`
	Currency          string `json:"currency,omitempty"`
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
	SourceID       string                                `json:"source_id,omitempty"`
	SourceType     string                                `json:"source_type,omitempty"`
	SourceURL      string                                `json:"source_url,omitempty"`
	Headline       string                                `json:"headline,omitempty"`
	Body           string                                `json:"body,omitempty"`
	MediaType      string                                `json:"media_type,omitempty"`
	ImageURL       string                                `json:"image_url,omitempty"`
	VideoURL       string                                `json:"video_url,omitempty"`
	ThumbnailURL   string                                `json:"thumbnail_url,omitempty"`
	CTWACLID       string                                `json:"ctwa_clid,omitempty"`
	WelcomeMessage *WHValueMessageReferralWelcomeMessage `json:"welcome_message,omitempty"`
}
type WHValueMessageReferralWelcomeMessage struct {
	Text string `json:"text,omitempty"`
}

// value - message - reaction
type WHValueMessageReaction struct {
	WhatsAppMessageID string `json:"message_id,omitempty"`
	Emoji             string `json:"emoji,omitempty"`
}

// value - message - identity
// webhook triggered when a customer's phone number or profile
// information has been updated
type WHValueMessageIdentity struct {
	Acknowledged     bool   `json:"acknowledged,omitempty"`
	CreatedTimestamp string `json:"created_timestamp,omitempty"`
	Hash             string `json:"hash,omitempty"`
}

// value - message - system
// when messages type is set to system, a customer has updated
// their phone number or profile information, this object
// is included in the messages object
type WHValueMessageSystem struct {
	Type          string `json:"type,omitempty"`
	WhatsAppID    string `json:"wa_id,omitempty"`
	NewWhatsAppID string `json:"new_wa_id,omitempty"`
	Identity      string `json:"identity,omitempty"`
	Body          string `json:"body,omitempty"`
	Customer      string `json:"customer,omitempty"`
}

// value - errors
type WHValueMessageError struct {
	Code      int                      `json:"code,omitempty"`
	Title     string                   `json:"title,omitempty"`
	Message   string                   `json:"message,omitempty"`
	Details   string                   `json:"details,omitempty"`
	ErrorData *WHValueMessageErrorData `json:"error_data,omitempty"`
	Href      string                   `json:"href,omitempty"`
}
type WHValueMessageErrorData struct {
	Details string `json:"details,omitempty"`
}

/*
 * template updates
 */
// template disable info
// only included if template disabled
type WHValueTemplateDisableInfo struct {
	DisableDate string `json:"disable_date,omitempty"`
}

// template other info
// only included if template locked or unlocked
type WHValueTemplateOtherInfo struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// template rejection info
// only included if template rejected with INVALID_FORMAT reason
type WHValueTemplateRejectionInfo struct {
	Reason         string `json:"reason,omitempty"`
	Recommendation string `json:"recommendation,omitempty"`
}

// value - message - unsupported
// when a message type is not supported by the API
type WHValueMessageUnsupported struct {
	Type string `json:"type,omitempty"`
}
