/*
 * see: https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/components
 *
 * the combined webhook payload type
 * messages
 * - check in entry.changes.value.messages.type for the type of message
 * - check for status of messages in entry.changes.value.statuses
 * - check for errors (for messages) in entry.changes.value.messages.errors
 * errors
 * - check in entry.changes.value.errors for the errors
 */
package messages

import components "github.com/bitaminco/types/facebook/whatsapp/message/components"

// webhook payload example
//
//	{
//	    "object": "whatsapp_business_account",
//	    "entry": [{
//	        "id": "WHATSAPP-BUSINESS-ACCOUNT-ID",
//	        "changes": [{
//	            "value": {
//	                "messaging_product": "whatsapp",
//	                "metadata": {
//	                    "display_phone_number": "PHONE-NUMBER",
//	                    "phone_number_id": "PHONE-NUMBER-ID"
//	                },
//	                "contacts": [{...}],
//	                "errors": [{...}],
//	                "messages": [{...}],
//	                "statuses": [{...}]
//	            },
//	            "field": "messages"
//	        }]
//	    }]
//	}
type Webhook struct {
	Object string         `json:"object,omitempty"`
	Entry  []WebhookEntry `json:"entry,omitempty"`
}
type WebhookEntry struct {
	WhatsAppBusinessAccountID string                `json:"id,omitempty"`
	Changes                   []WebhookEntryChanges `json:"changes,omitempty"`
}
type WebhookEntryChanges struct {
	Value *WebhookEntryChangesValue `json:"value,omitempty"`
	Field string                    `json:"field,omitempty"`
}
type WebhookEntryChangesValue struct {
	MessagingProduct string                            `json:"messaging_product,omitempty"`
	Metadata         *components.WHValueMetadata       `json:"metadata,omitempty"`
	Contacts         []components.WHValueContact       `json:"contacts,omitempty"`
	Messages         []WebhookEntryChangesValueMessage `json:"messages,omitempty"`
	Statuses         []components.WHValueStatus        `json:"statuses,omitempty"`
	Errors           []components.WHValueError         `json:"errors,omitempty"`
}
type WebhookEntryChangesValueMessage struct {
	*components.WHValueMessageBase
	Context     *components.WHValueMessageContext     `json:"context,omitempty"`
	Text        *components.WHValueMessageText        `json:"text,omitempty"`
	Image       *components.WHValueMessageImage       `json:"image,omitempty"`
	Audio       *components.WHValueMessageAudio       `json:"audio,omitempty"`
	Video       *components.WHValueMessageVideo       `json:"video,omitempty"`
	Document    *components.WHValueMessageDocument    `json:"document,omitempty"`
	Sticker     *components.WHValueMessageSticker     `json:"sticker,omitempty"`
	Location    *components.WHValueMessageLocation    `json:"location,omitempty"`
	Button      *components.WHValueMessageButton      `json:"button,omitempty"`
	Interactive *components.WHValueMessageInteractive `json:"interactive,omitempty"`
	Order       *components.WHValueMessageOrder       `json:"order,omitempty"`
	Referral    *components.WHValueMessageReferral    `json:"referral,omitempty"`
	Reaction    *components.WHValueMessageReaction    `json:"reaction,omitempty"`
	Identity    *components.WHValueMessageIdentity    `json:"identity,omitempty"`
	System      *components.WHValueMessageSystem      `json:"system,omitempty"`
	Contacts    []components.WHValueMessageContact    `json:"contacts,omitempty"`
	Errors      []components.WHValueMessageError      `json:"errors,omitempty"`
}
