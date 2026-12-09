/*
 * types bitamin defines on top of instagram
 * (not part of the instagram api's wire format)
 */

package instagram

// a value of the 'instagram.message_type' enum of the database
// bitamin's own classification of a message: the webhook only has the
// 'type' of each attachment, which the app maps to one of these
type MessageType string

const (
	// regular messages
	MessageTypeText       MessageType = "text"
	MessageTypeImage      MessageType = "image"
	MessageTypeVideo      MessageType = "video"
	MessageTypeAudio      MessageType = "audio"
	MessageTypeFile       MessageType = "file"
	MessageTypeLikeHeart  MessageType = "like_heart"
	MessageTypeMediaShare MessageType = "media_share" // outgoing share of the account's own post

	// incoming
	MessageTypeIgPost      MessageType = "ig_post"
	MessageTypeIgReel      MessageType = "ig_reel"
	MessageTypeStory       MessageType = "story" // story reply or story mention
	MessageTypeQuickReply  MessageType = "quick_reply"
	MessageTypePostback    MessageType = "postback"
	MessageTypeReferral    MessageType = "referral" // a referral without a message
	MessageTypeUnsupported MessageType = "unsupported"

	// interactive messages
	MessageTypeQuickReplies    MessageType = "quick_replies"
	MessageTypeGenericTemplate MessageType = "generic_template"
	MessageTypeButtonTemplate  MessageType = "button_template"
)

// a value of the 'instagram.story_interaction' enum of the database
// how a 'story' message refers to the story
type StoryInteraction string

const (
	StoryInteractionReply   StoryInteraction = "reply"
	StoryInteractionMention StoryInteraction = "mention"
)

// a value of the 'instagram.response_type' enum of the database
// what the user tapped: a quick reply, or a postback (template button,
// ice breaker or persistent menu item)
type ResponseType string

const (
	ResponseTypeQuickReply ResponseType = "quick_reply"
	ResponseTypePostback   ResponseType = "postback"
)

// a value of the 'instagram.reaction_by' enum of the database
type ReactionBy string

const (
	ReactionByUser     ReactionBy = "user"
	ReactionByBusiness ReactionBy = "business"
)
