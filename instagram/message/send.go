/*
 * send a message to an instagram user
 * POST /<INSTAGRAM_ACCOUNT_ID>/messages
 *
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/generic-template
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/button-template
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/quick-replies
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/private-replies
 *
 * 'omitempty' and pointers to structs are used as in whatsapp/message/send.go:
 * a field that is not set is left out of the request
 */

package message

/*
 *
 * request
 *
 */

// main type to send a message via the instagram api
// a message:     'recipient' and 'message' (and 'reply_to' to reply to a message)
// a reaction:    'recipient', 'sender_action' (react / unreact) and 'payload'
// typing / seen: 'recipient' and 'sender_action' (typing_on, typing_off, mark_seen)
type SendRequest struct {
	Recipient    *SendRecipient       `json:"recipient"`
	Message      *SendMessage         `json:"message,omitempty"`
	ReplyTo      *SendReplyTo         `json:"reply_to,omitempty"`
	SenderAction string               `json:"sender_action,omitempty"`
	Payload      *SendReactionPayload `json:"payload,omitempty"`
}

// values of 'sender_action'
const (
	SenderActionReact     = "react"
	SenderActionUnreact   = "unreact"
	SenderActionTypingOn  = "typing_on"
	SenderActionTypingOff = "typing_off"
	SenderActionMarkSeen  = "mark_seen"
)

// recipient
// 'id' is the instagram-scoped id of the user (IGSID)
// 'comment_id' instead of 'id' sends a private reply to the author of a comment
type SendRecipient struct {
	ID        string `json:"id,omitempty"`
	CommentID string `json:"comment_id,omitempty"`
}

// reply
type SendReplyTo struct {
	InstagramMessageID string `json:"mid"`
}

// reaction
// 'reaction' is left out to remove the reaction (sender_action unreact)
type SendReactionPayload struct {
	InstagramMessageID string `json:"message_id"`
	Reaction           string `json:"reaction,omitempty"`
}

/*
 * message
 * text:                 'text'
 * images:               'attachments' (up to ten, type image)
 * audio, video, file:   'attachment'
 * like heart sticker:   'attachment' (type like_heart, no payload)
 * post share:           'attachment' (type MEDIA_SHARE, payload id)
 * template:             'attachment' (type template)
 * quick replies:        'text' and 'quick_replies'
 */
type SendMessage struct {
	Text         string           `json:"text,omitempty"`
	Attachment   *SendAttachment  `json:"attachment,omitempty"`
	Attachments  []SendAttachment `json:"attachments,omitempty"`
	QuickReplies []SendQuickReply `json:"quick_replies,omitempty"`
}

// values of the 'type' of an attachment
const (
	AttachmentTypeImage      = "image"
	AttachmentTypeAudio      = "audio"
	AttachmentTypeVideo      = "video"
	AttachmentTypeFile       = "file"
	AttachmentTypeLikeHeart  = "like_heart"
	AttachmentTypeMediaShare = "MEDIA_SHARE"
	AttachmentTypeTemplate   = "template"
)

// attachment
type SendAttachment struct {
	Type    string                 `json:"type"`
	Payload *SendAttachmentPayload `json:"payload,omitempty"`
}

/*
 * payload of an attachment
 * media:            'url' or 'attachment_id'
 * post share:       'id' (id of the post, which the account must own)
 * generic template: 'template_type' generic and 'elements' (up to ten; more than one is a carousel)
 * button template:  'template_type' button, 'text' and 'buttons' (one to three)
 */
type SendAttachmentPayload struct {
	URL          string                `json:"url,omitempty"`
	AttachmentID string                `json:"attachment_id,omitempty"`
	ID           string                `json:"id,omitempty"`
	TemplateType string                `json:"template_type,omitempty"`
	Text         string                `json:"text,omitempty"`
	Elements     []SendTemplateElement `json:"elements,omitempty"`
	Buttons      []SendButton          `json:"buttons,omitempty"`
}

// values of 'template_type'
const (
	TemplateTypeGeneric = "generic"
	TemplateTypeButton  = "button"
)

// element of a generic template
// 'default_action' is a web_url button without a title
type SendTemplateElement struct {
	Title         string       `json:"title"`
	Subtitle      string       `json:"subtitle,omitempty"`
	ImageURL      string       `json:"image_url,omitempty"`
	DefaultAction *SendButton  `json:"default_action,omitempty"`
	Buttons       []SendButton `json:"buttons,omitempty"`
}

// values of the 'type' of a button
const (
	ButtonTypeWebURL   = "web_url"
	ButtonTypePostback = "postback"
)

// button
// web_url:  'url'
// postback: 'payload' (returned in the postback webhook)
type SendButton struct {
	Type    string `json:"type"`
	Title   string `json:"title,omitempty"`
	URL     string `json:"url,omitempty"`
	Payload string `json:"payload,omitempty"`
}

// value of 'content_type' of a quick reply
const QuickReplyContentTypeText = "text"

// quick reply
// 'content_type' is always "text"
// 'payload' is returned in the message webhook when the reply is tapped
type SendQuickReply struct {
	ContentType string `json:"content_type"`
	Title       string `json:"title"`
	Payload     string `json:"payload"`
}

/*
 *
 * response
 *
 */

// combined response type for all message sending requests
type SendResponse struct {
	SendResponseSuccess
	Error *SendResponseError `json:"error,omitempty"`
}

// response object on success
// 'recipient_id' is the instagram-scoped id of the user (IGSID)
// a sender action answers only 'recipient_id'
type SendResponseSuccess struct {
	RecipientID        string `json:"recipient_id"`
	InstagramMessageID string `json:"message_id"`
}

// error response
// 'is_transient' - meta flags the error as temporary, worth a retry
// see: https://developers.facebook.com/docs/graph-api/guides/error-handling
type SendResponseError struct {
	Message      string `json:"message"`
	Type         string `json:"type"`
	Code         int    `json:"code"`
	ErrorSubcode int    `json:"error_subcode"`
	IsTransient  bool   `json:"is_transient"`
	FBtraceID    string `json:"fbtrace_id"`
}
