/*
 * types bitamin defines on top of rcs
 * (not part of the provider's wire format)
 */

package rcs

// a value of the 'rcs.message_type' enum of the database
// bitamin's own classification of a message: the provider tells the kind
// of a message only by which of its fields is set
type MessageType string

const (
	// outgoing
	MessageTypeText     MessageType = "text"
	MessageTypeFile     MessageType = "file"
	MessageTypeRichCard MessageType = "rich_card"
	MessageTypeCarousel MessageType = "carousel"

	// incoming
	MessageTypeLocation           MessageType = "location"
	MessageTypeSuggestionResponse MessageType = "suggestion_response"
	MessageTypeUnsupported        MessageType = "unsupported"
)
