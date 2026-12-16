package custom

// MessageType classifies RCS messages using the rcs.message_type database enum.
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
