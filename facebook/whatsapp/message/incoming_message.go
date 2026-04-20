package messages

import components "github.com/bitaminco/types/facebook/whatsapp/message/components"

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
	Metadata                  components.WHValueMetadata   `json:"metadata"`
	Contacts                  []components.WHValueContact  `json:"contacts"`
	Messages                  []IncomingMessagePayloadData `json:"messages"`
	Status                    []components.WHValueStatus   `json:"statuses"`
}
type IncomingMessagePayloadData struct {
	components.WHValueMessageBase
	Context     components.WHValueMessageContext     `json:"context"`
	Text        components.WHValueMessageText        `json:"text"`
	Image       components.WHValueMessageImage       `json:"image"`
	Audio       components.WHValueMessageAudio       `json:"audio"`
	Video       components.WHValueMessageVideo       `json:"video"`
	Document    components.WHValueMessageDocument    `json:"document"`
	Sticker     components.WHValueMessageSticker     `json:"sticker"`
	Location    components.WHValueMessageLocation    `json:"location"`
	Button      components.WHValueMessageButton      `json:"button"`
	Interactive components.WHValueMessageInteractive `json:"interactive"`
	Contact     components.WHValueMessageContact     `json:"contact"`
	Order       components.WHValueMessageOrder       `json:"order"`
	Revoke      components.WHValueMessageRevoke      `json:"revoke"`
	Referral    components.WHValueMessageReferral    `json:"referral"`
	Reaction    components.WHValueMessageReaction    `json:"reaction"`
	Errors      []components.WHValueMessageError     `json:"errors"`
}
