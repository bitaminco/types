/*
 * type for changing the read status of a user's incoming message
 * see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/mark-message-as-read
 *
 * typing indicator:
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/typing-indicators
 */

package messages

// request body example
//
//	{
//		"messaging_product": "whatsapp",
//		"status": "read",
//		"message_id": "MESSAGE_ID"
//		"typing_indicator": {
//			"type": "text"
//		}
//	}
type ReadReceiptRequest struct {
	MessagingProduct  string           `json:"messaging_product"`
	Status            string           `json:"status"`
	WhatsAppMessageID string           `json:"message_id"`
	TypingIndicator   *TypingIndicator `json:"typing_indicator,omitempty"`
}
type TypingIndicator struct {
	Type string `json:"type"`
}
