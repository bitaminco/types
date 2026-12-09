/*
 * see: https://developers.facebook.com/docs/instagram-platform/webhooks
 * see: https://developers.facebook.com/docs/instagram-platform/webhooks/examples
 *
 * the combined webhook payload type
 * messaging
 * - entry.messaging holds one item per event; which of 'message', 'postback',
 *   'referral', 'read', 'reaction' and 'message_edit' is set tells its kind
 * - an item with message.is_echo is a message the account itself sent
 * comments and mentions
 * - entry.changes holds one item per event; check its 'field'
 *
 * no need to have 'omitempty' as it applies only to json marshalling
 */
package message

import "encoding/json"

// webhook payload example
//
//	{
//	    "object": "instagram",
//	    "entry": [{
//	        "id": "INSTAGRAM-ACCOUNT-ID",
//	        "time": TIME,
//	        "messaging": [{
//	            "sender": { "id": "INSTAGRAM-SCOPED-ID" },
//	            "recipient": { "id": "INSTAGRAM-ACCOUNT-ID" },
//	            "timestamp": TIMESTAMP,
//	            "message": {...}
//	        }]
//	    }]
//	}
type Webhook struct {
	Object string         `json:"object"`
	Entry  []WebhookEntry `json:"entry"`
}
type WebhookEntry struct {
	InstagramAccountID string             `json:"id"`
	Time               int64              `json:"time"`
	Messaging          []WebhookMessaging `json:"messaging"`
	Changes            []WebhookChange    `json:"changes"`
}

// entry - messaging
// incoming: 'sender' is the user and 'recipient' is the account
// outgoing: 'sender' is the account and 'recipient' is the user
type WebhookMessaging struct {
	Sender      *WHUser        `json:"sender"`
	Recipient   *WHUser        `json:"recipient"`
	Timestamp   int64          `json:"timestamp"`
	Message     *WHMessage     `json:"message"`
	Postback    *WHPostback    `json:"postback"`
	Referral    *WHReferral    `json:"referral"`
	Read        *WHRead        `json:"read"`
	Reaction    *WHReaction    `json:"reaction"`
	MessageEdit *WHMessageEdit `json:"message_edit"`
}

// the account, or the instagram-scoped id of the user (IGSID)
type WHUser struct {
	ID string `json:"id"`
}

/*
 * messaging - message
 * 'is_echo'        - sent by the account itself
 * 'is_deleted'     - the user deleted the message
 * 'is_self'        - a test message the account sent to itself
 * 'is_unsupported' - the message holds media the api does not support
 * 'quick_reply'    - the user tapped a quick reply
 * 'referral'       - the user came from a click-to-instagram-direct ad
 * 'reply_to'       - the user replied to a message or to a story
 * 'admin_text' and 'handoff_reason' - a notice that the conversation was
 *                    handed over ('mid' and 'text' may be missing)
 */
type WHMessage struct {
	InstagramMessageID string                `json:"mid"`
	Text               string                `json:"text"`
	Attachments        []WHMessageAttachment `json:"attachments"`
	IsEcho             bool                  `json:"is_echo"`
	IsDeleted          bool                  `json:"is_deleted"`
	IsSelf             bool                  `json:"is_self"`
	IsUnsupported      bool                  `json:"is_unsupported"`
	QuickReply         *WHMessageQuickReply  `json:"quick_reply"`
	Referral           *WHMessageReferral    `json:"referral"`
	ReplyTo            *WHMessageReplyTo     `json:"reply_to"`
	AdminText          string                `json:"admin_text"`
	HandoffReason      string                `json:"handoff_reason"`
}

// message - attachment
// type: image (also gif and sticker), audio, video, file, media, share,
// ig_post, ig_reel, reel, story, ig_story, story_mention
type WHMessageAttachment struct {
	Type    string                      `json:"type"`
	Payload *WHMessageAttachmentPayload `json:"payload"`
}
type WHMessageAttachmentPayload struct {
	URL string `json:"url"`
}

// values of the 'type' of a webhook attachment
// 'share' and 'reel' are older names of 'ig_post' and 'ig_reel'
const (
	WHAttachmentTypeImage        = "image"
	WHAttachmentTypeAudio        = "audio"
	WHAttachmentTypeVideo        = "video"
	WHAttachmentTypeFile         = "file"
	WHAttachmentTypeMedia        = "media"
	WHAttachmentTypeShare        = "share"
	WHAttachmentTypeIgPost       = "ig_post"
	WHAttachmentTypeIgReel       = "ig_reel"
	WHAttachmentTypeReel         = "reel"
	WHAttachmentTypeStory        = "story"
	WHAttachmentTypeIgStory      = "ig_story"
	WHAttachmentTypeStoryMention = "story_mention"
)

// message - quick reply
type WHMessageQuickReply struct {
	Payload string `json:"payload"`
}

// message - referral
// when a user clicks an ad that opens a conversation with the account
type WHMessageReferral struct {
	Ref            string                           `json:"ref"`
	AdID           string                           `json:"ad_id"`
	Source         string                           `json:"source"`
	Type           string                           `json:"type"`
	AdsContextData *WHMessageReferralAdsContextData `json:"ads_context_data"`
}
type WHMessageReferralAdsContextData struct {
	AdTitle  string `json:"ad_title"`
	PhotoURL string `json:"photo_url"`
	VideoURL string `json:"video_url"`
}

// message - reply to
// 'mid' for a reply to a message, 'story' for a reply to a story
type WHMessageReplyTo struct {
	InstagramMessageID string                 `json:"mid"`
	Story              *WHMessageReplyToStory `json:"story"`
}
type WHMessageReplyToStory struct {
	URL string `json:"url"`
	ID  string `json:"id"`
}

// messaging - postback
// the user tapped a postback button of a template
type WHPostback struct {
	InstagramMessageID string `json:"mid"`
	Title              string `json:"title"`
	Payload            string `json:"payload"`
}

// messaging - referral
// the user opened the conversation from an ig.me link
type WHReferral struct {
	Ref    string `json:"ref"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

// messaging - read
// the user has seen the message
type WHRead struct {
	InstagramMessageID string `json:"mid"`
}

// messaging - reaction
// action: react, unreact ('reaction' and 'emoji' are left out for unreact)
type WHReaction struct {
	InstagramMessageID string `json:"mid"`
	Action             string `json:"action"`
	Reaction           string `json:"reaction"`
	Emoji              string `json:"emoji"`
}

// values of 'action' of a reaction
const (
	WHReactionActionReact   = "react"
	WHReactionActionUnreact = "unreact"
)

// messaging - message edit
// the user edited a message; 'num_edit' counts the edits of the message
type WHMessageEdit struct {
	InstagramMessageID string      `json:"mid"`
	Text               string      `json:"text"`
	NumEdit            json.Number `json:"num_edit"`
}

// entry - changes
// field: comments, live_comments, mentions
type WebhookChange struct {
	Field string         `json:"field"`
	Value *WHChangeValue `json:"value"`
}

// values of 'field' of a change
const (
	WHChangeFieldComments     = "comments"
	WHChangeFieldLiveComments = "live_comments"
	WHChangeFieldMentions     = "mentions"
)

// changes - value
// comments and live_comments: 'from', 'media', 'parent_id', 'text' and the id
// of the comment, in 'comment_id' or in 'id'
// mentions: 'media_id', and 'comment_id' when the mention is in a comment
type WHChangeValue struct {
	From      *WHChangeFrom  `json:"from"`
	Media     *WHChangeMedia `json:"media"`
	ID        string         `json:"id"`
	ParentID  string         `json:"parent_id"`
	Text      string         `json:"text"`
	MediaID   string         `json:"media_id"`
	CommentID string         `json:"comment_id"`
}
type WHChangeFrom struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}
type WHChangeMedia struct {
	ID               string `json:"id"`
	AdID             string `json:"ad_id"`
	AdTitle          string `json:"ad_title"`
	OriginalMediaID  string `json:"original_media_id"`
	MediaProductType string `json:"media_product_type"`
}
