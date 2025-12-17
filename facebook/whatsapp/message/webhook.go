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
	Time                      int64                 `json:"time,omitempty"`
	Changes                   []WebhookEntryChanges `json:"changes,omitempty"`
}
type WebhookEntryChanges struct {
	Value *WebhookEntryChangesValue `json:"value,omitempty"`
	Field string                    `json:"field,omitempty"`
}
type WebhookEntryChangesValue struct {
	MessagingProduct                 string                                   `json:"messaging_product,omitempty"`
	Metadata                         *components.WHValueMetadata              `json:"metadata,omitempty"`
	Contacts                         []components.WHValueContact              `json:"contacts,omitempty"`
	Messages                         []WebhookEntryChangesValueMessage        `json:"messages,omitempty"`
	Statuses                         []components.WHValueStatus               `json:"statuses,omitempty"`
	Errors                           []components.WHValueError                `json:"errors,omitempty"`
	Event                            string                                   `json:"event,omitempty"`
	MessageTemplateID                int64                                    `json:"message_template_id,omitempty"`
	MessageTemplateName              string                                   `json:"message_template_name,omitempty"`
	MessageTemplateLanguage          string                                   `json:"message_template_language,omitempty"`
	Reason                           string                                   `json:"reason,omitempty"`
	MessageTemplateCategory          string                                   `json:"message_template_category,omitempty"`
	PreviousQualityScore             string                                   `json:"previous_quality_score,omitempty"`
	NewQualityScore                  string                                   `json:"new_quality_score,omitempty"`
	DisableInfo                      *components.WHValueTemplateDisableInfo   `json:"disable_info,omitempty"`
	OtherInfo                        *components.WHValueTemplateOtherInfo     `json:"other_info,omitempty"`
	RejectionInfo                    *components.WHValueTemplateRejectionInfo `json:"rejection_info,omitempty"`
	DisplayPhoneNumber               string                                   `json:"display_phone_number,omitempty"`
	CurrentLimit                     string                                   `json:"current_limit,omitempty"`
	PreviousCategory                 string                                   `json:"previous_category,omitempty"`
	NewCategory                      string                                   `json:"new_category,omitempty"`
	CorrectCategory                  string                                   `json:"correct_category,omitempty"`
	CategoryUpdateTimestamp          int64                                    `json:"category_update_timestamp,omitempty"`
	MaxDailyConversationPerPhone     int                                      `json:"max_daily_conversation_per_phone,omitempty"`
	MaxDailyConversationsPerBusiness int                                      `json:"max_daily_conversations_per_business,omitempty"`
	MaxPhoneNumbersPerBusiness       int                                      `json:"max_phone_numbers_per_business,omitempty"`
	MaxPhoneNumbersPerWaba           int                                      `json:"max_phone_numbers_per_waba,omitempty"`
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
	Unsupported *components.WHValueMessageUnsupported `json:"unsupported,omitempty"`
	Contacts    []components.WHValueMessageContact    `json:"contacts,omitempty"`
	Errors      []components.WHValueMessageError      `json:"errors,omitempty"`
}
