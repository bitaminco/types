/*
 * types bitamin defines on top of whatsapp
 * (not part of the cloud api's wire format)
 */

package whatsapp

import "github.com/bitaminco/types/whatsapp/message"

// a value of the 'whatsapp.message_type' enum of the database
// bitamin's own classification of a message: the cloud api only has the
// coarser 'type' of a message ("interactive", "template", ...)
type MessageType string

const (
	// regular messages
	MessageTypeText     MessageType = "text"
	MessageTypeImage    MessageType = "image"
	MessageTypeAudio    MessageType = "audio"
	MessageTypeVideo    MessageType = "video"
	MessageTypeDocument MessageType = "document"
	MessageTypeSticker  MessageType = "sticker"
	MessageTypeReaction MessageType = "reaction"
	MessageTypeLocation MessageType = "location"
	MessageTypeContacts MessageType = "contacts"

	// interactive messages
	MessageTypeInteractiveAddressMessage         MessageType = "interactive_address_message"
	MessageTypeInteractiveButton                 MessageType = "interactive_button"
	MessageTypeInteractiveCTAURL                 MessageType = "interactive_cta_url"
	MessageTypeInteractiveList                   MessageType = "interactive_list"
	MessageTypeInteractiveLocationRequestMessage MessageType = "interactive_location_request_message"
	MessageTypeInteractiveCarousel               MessageType = "interactive_carousel"

	// template messages
	MessageTypeTemplateAuthentication       MessageType = "template_authentication"
	MessageTypeTemplateCoupon               MessageType = "template_coupon"
	MessageTypeTemplateCatalog              MessageType = "template_catalog"
	MessageTypeTemplateInteractive          MessageType = "template_interactive"
	MessageTypeTemplateLimitedTimeOffer     MessageType = "template_limited_time_offer"
	MessageTypeTemplateMediaCardCarousel    MessageType = "template_media_card_carousel"
	MessageTypeTemplateMultiProductMessage  MessageType = "template_multi_product_message"
	MessageTypeTemplateProductCardCarousel  MessageType = "template_product_card_carousel"
	MessageTypeTemplateSingleProductMessage MessageType = "template_single_product_message"
	MessageTypeTemplateText                 MessageType = "template_text"
	MessageTypeTemplateMedia                MessageType = "template_media"

	// incoming messages
	MessageTypeButton      MessageType = "button"
	MessageTypeInteractive MessageType = "interactive"
	MessageTypeOrder       MessageType = "order"
	MessageTypeSystem      MessageType = "system"
	MessageTypeUnsupported MessageType = "unsupported"
)

/*
 * receive type to be sent to the frontend to draw incoming messages
 * not to be used for actually receiving messages
 * An incoming message from the webhook is stored in the database via this type
 * and then also retrieved from the server database via this type
 * and this type is then sent to the frontend from which they draw
 * the incoming message onto the webapp for the user to view
 * actual incoming messages are then consumed by the webhook type
 */
type IncomingMessagePayload struct {
	WhatsAppBusinessAccountID string                       `json:"id"`
	Metadata                  message.WHValueMetadata      `json:"metadata"`
	Contacts                  []message.WHValueContact     `json:"contacts"`
	Messages                  []IncomingMessagePayloadData `json:"messages"`
	Status                    []message.WHValueStatus      `json:"statuses"`
}
type IncomingMessagePayloadData struct {
	message.WHValueMessageBase
	Context     message.WHValueMessageContext     `json:"context"`
	Text        message.WHValueMessageText        `json:"text"`
	Image       message.WHValueMessageImage       `json:"image"`
	Audio       message.WHValueMessageAudio       `json:"audio"`
	Video       message.WHValueMessageVideo       `json:"video"`
	Document    message.WHValueMessageDocument    `json:"document"`
	Sticker     message.WHValueMessageSticker     `json:"sticker"`
	Location    message.WHValueMessageLocation    `json:"location"`
	Button      message.WHValueMessageButton      `json:"button"`
	Interactive message.WHValueMessageInteractive `json:"interactive"`
	Contact     message.WHValueMessageContact     `json:"contact"`
	Order       message.WHValueMessageOrder       `json:"order"`
	Revoke      message.WHValueMessageRevoke      `json:"revoke"`
	Referral    message.WHValueMessageReferral    `json:"referral"`
	Reaction    message.WHValueMessageReaction    `json:"reaction"`
	Errors      []message.WHValueMessageError     `json:"errors"`
}
