/*
 * what the provider posts to the webhook of an rcs agent
 * the types follow google's rcs business messaging (rbm) api, not what jio posts:
 * jio's own webhook shape is in console-server (internal/utility/rcs/webhooks.go)
 * see: https://developers.google.com/business-communications/rcs-business-messaging/guides/integrate/webhooks
 * see: https://developers.google.com/business-communications/rcs-business-messaging/guides/build/messages/receive
 * see: https://developers.google.com/business-communications/rcs-business-messaging/guides/build/events
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/UserMessage
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/UserEvent
 *
 * - Webhook is the envelope: its message.data is base64 of the json of a WebhookData
 * - WebhookData is a message the user sent, or an event about a message or the user;
 *   which of its fields are set tells its kind
 *
 * no need to have 'omitempty' as it applies only to json marshalling
 */
package message

// webhook payload example
//
//	{
//	    "message": {
//	        "attributes": {
//	            "business_id": "AGENT-ID",
//	            "event_type": "EVENT-TYPE",
//	            "product": "RBM",
//	            "project_number": "PROJECT-NUMBER",
//	            "type": "TYPE"
//	        },
//	        "data": "BASE64-OF-THE-JSON-OF-A-WEBHOOK-DATA",
//	        "messageId": "ID",
//	        "publishTime": "TIME"
//	    },
//	    "subscription": "SUBSCRIPTION"
//	}
type Webhook struct {
	Message      *WebhookMessage `json:"message"`
	Subscription string          `json:"subscription"`
}
type WebhookMessage struct {
	Attributes  *WebhookMessageAttributes `json:"attributes"`
	Data        string                    `json:"data"`
	MessageID   string                    `json:"messageId"`
	PublishTime string                    `json:"publishTime"`
}
type WebhookMessageAttributes struct {
	Type          string `json:"type"`
	EventType     string `json:"event_type"`
	BusinessID    string `json:"business_id"`
	Product       string `json:"product"`
	ProjectNumber string `json:"project_number"`
}

// request the provider posts once to verify a webhook
// answered with status 200 and 'secret' as the body
type WebhookVerification struct {
	ClientToken string `json:"clientToken"`
	Secret      string `json:"secret"`
}

/*
 * decoded 'data' of a webhook
 *
 * a message the user sent (rbm UserMessage)
 * - 'messageId' and one of 'text', 'userFile', 'location', 'suggestionResponse'
 *
 * an event about a message or the user (rbm UserEvent)
 * - 'eventId' and 'eventType'
 * - 'messageId' is the id of the agent's message, for DELIVERED and READ
 * - a tap on a suggested action comes with 'eventId' and 'suggestionResponse'
 *
 * an event about a message the provider revoked as it expired (rbm ServerEvent)
 * - 'eventId', 'eventType', 'messageId', and 'phoneNumber' in place of 'senderPhoneNumber'
 *
 * 'sendTime' is RFC 3339
 */
type WebhookData struct {
	SenderPhoneNumber  string              `json:"senderPhoneNumber"`
	PhoneNumber        string              `json:"phoneNumber"`
	AgentID            string              `json:"agentId"`
	SendTime           string              `json:"sendTime"`
	RCSMessageID       string              `json:"messageId"`
	Text               string              `json:"text"`
	UserFile           *UserFile           `json:"userFile"`
	Location           *LatLng             `json:"location"`
	SuggestionResponse *SuggestionResponse `json:"suggestionResponse"`
	EventID            string              `json:"eventId"`
	EventType          EventType           `json:"eventType"`
}

// kind of an event
type EventType string

const (
	// about a message of the agent
	EventTypeDelivered EventType = "DELIVERED"
	EventTypeRead      EventType = "READ"

	// about the user
	EventTypeIsTyping    EventType = "IS_TYPING"
	EventTypeSubscribe   EventType = "SUBSCRIBE"
	EventTypeUnsubscribe EventType = "UNSUBSCRIBE"

	// about a message of the agent that expired before it was delivered
	EventTypeTTLExpirationRevoked      EventType = "TTL_EXPIRATION_REVOKED"
	EventTypeTTLExpirationRevokeFailed EventType = "TTL_EXPIRATION_REVOKE_FAILED"
)

// data - user file
// 'thumbnail' comes with images and videos
type UserFile struct {
	Thumbnail *FileInfo `json:"thumbnail"`
	Payload   *FileInfo `json:"payload"`
}
type FileInfo struct {
	MimeType      string `json:"mimeType"`
	FileSizeBytes int64  `json:"fileSizeBytes"`
	FileName      string `json:"fileName"`
	FileURI       string `json:"fileUri"`
}

// data - suggestion response
// the user tapped a suggested reply or a suggested action
// 'postbackData' is the postback data of the suggestion
type SuggestionResponse struct {
	PostbackData string                 `json:"postbackData"`
	Text         string                 `json:"text"`
	Type         SuggestionResponseType `json:"type"`
}

// kind of the suggestion the user tapped
// the values are those the database allows in rcs.ce_suggestion_responses
type SuggestionResponseType string

const (
	SuggestionResponseTypeUnknown SuggestionResponseType = "UNKNOWN"
	SuggestionResponseTypeReply   SuggestionResponseType = "REPLY"
	SuggestionResponseTypeAction  SuggestionResponseType = "ACTION"
)
