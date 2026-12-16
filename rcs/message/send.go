/*
 * send a message from an rcs agent to a user
 * POST   /v1/phones/{E.164}/agentMessages?messageId={uuid}&agentId={agent}
 * DELETE /v1/phones/{E.164}/agentMessages/{messageId}?agentId={agent}
 *        (revoke a message that is not delivered yet)
 *
 * the types follow google's rcs business messaging (rbm) reference, not what jio takes:
 * jio's own send shape is in console-server (internal/utility/rcs)
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/phones.agentMessages
 *
 * left out: the fields rbm sets only for phone numbers in the united states
 * ('richMessageClassification', 'totalPayloadSizeBytes', 'carrier') and the
 * deprecated 'fileName'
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

// main type to send a message via the rcs api (rbm AgentMessage)
// 'expireTime' or 'ttl' (not both) revokes the message if it is not
// delivered in time: 'expireTime' is RFC 3339, 'ttl' is seconds ("3.5s")
type AgentMessage struct {
	ContentMessage     *AgentContentMessage `json:"contentMessage,omitempty"`
	MessageTrafficType MessageTrafficType   `json:"messageTrafficType,omitempty"`
	ExpireTime         string               `json:"expireTime,omitempty"`
	TTL                string               `json:"ttl,omitempty"`
}

// request to send a message via the rcs api
type SendRequest AgentMessage

// what the message is for
// when left out, the use case of the agent decides
type MessageTrafficType string

const (
	MessageTrafficTypeAuthentication  MessageTrafficType = "AUTHENTICATION"
	MessageTrafficTypeTransaction     MessageTrafficType = "TRANSACTION"
	MessageTrafficTypePromotion       MessageTrafficType = "PROMOTION"
	MessageTrafficTypeServiceRequest  MessageTrafficType = "SERVICEREQUEST"
	MessageTrafficTypeAcknowledgement MessageTrafficType = "ACKNOWLEDGEMENT"
)

/*
 * content of a message
 * one of:
 * text:      'text' (up to 3072 characters)
 * file:      'uploadedRbmFile' (an uploaded file) or 'contentInfo' (a public url)
 * rich card: 'richCard'
 * 'suggestions' (up to 11) are shown as chips below any of them
 */
type AgentContentMessage struct {
	Text            string           `json:"text,omitempty"`
	UploadedRbmFile *UploadedRbmFile `json:"uploadedRbmFile,omitempty"`
	ContentInfo     *ContentInfo     `json:"contentInfo,omitempty"`
	RichCard        *RichCard        `json:"richCard,omitempty"`
	Suggestions     []Suggestion     `json:"suggestions,omitempty"`
}

// a file that was uploaded (see MediaUploadResponse of the rcs package)
type UploadedRbmFile struct {
	FileName      string `json:"fileName,omitempty"`
	ThumbnailName string `json:"thumbnailName,omitempty"`
}

// a file at a public url
// 'forceRefresh' fetches the file again instead of using the provider's copy
type ContentInfo struct {
	FileURL      string `json:"fileUrl,omitempty"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
	ForceRefresh bool   `json:"forceRefresh,omitempty"`
}

/*
 *
 * rich card
 *
 */

// rich card -- one of a standalone card or a carousel of cards
type RichCard struct {
	StandaloneCard *StandaloneCard `json:"standaloneCard,omitempty"`
	CarouselCard   *CarouselCard   `json:"carouselCard,omitempty"`
}

// standalone card
// 'thumbnailImageAlignment' applies to a horizontal card
type StandaloneCard struct {
	CardOrientation         string       `json:"cardOrientation,omitempty"`
	ThumbnailImageAlignment string       `json:"thumbnailImageAlignment,omitempty"`
	CardContent             *CardContent `json:"cardContent,omitempty"`
}

// values of 'cardOrientation'
const (
	CardOrientationHorizontal = "HORIZONTAL"
	CardOrientationVertical   = "VERTICAL"
)

// values of 'thumbnailImageAlignment'
const (
	ThumbnailImageAlignmentLeft  = "LEFT"
	ThumbnailImageAlignmentRight = "RIGHT"
)

// carousel of cards (2 to 10)
type CarouselCard struct {
	CardWidth    string        `json:"cardWidth,omitempty"`
	CardContents []CardContent `json:"cardContents,omitempty"`
}

// values of 'cardWidth'
const (
	CardWidthSmall  = "SMALL"
	CardWidthMedium = "MEDIUM"
)

// content of a card
// 'title' (up to 200 characters), 'description' (up to 2000 characters)
// and 'suggestions' (up to 4)
type CardContent struct {
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	Media       *Media       `json:"media,omitempty"`
	Suggestions []Suggestion `json:"suggestions,omitempty"`
}

// media of a card
// the file is one of 'uploadedRbmFile' or 'contentInfo'
type Media struct {
	Height             string           `json:"height,omitempty"`
	ContentDescription string           `json:"contentDescription,omitempty"`
	ScalingMode        string           `json:"scalingMode,omitempty"`
	UploadedRbmFile    *UploadedRbmFile `json:"uploadedRbmFile,omitempty"`
	ContentInfo        *ContentInfo     `json:"contentInfo,omitempty"`
}

// values of the 'height' of the media of a card
const (
	MediaHeightShort  = "SHORT"
	MediaHeightMedium = "MEDIUM"
	MediaHeightTall   = "TALL"
)

// values of the 'scalingMode' of the media of a card
const (
	MediaScalingModeCropToFill = "CROP_TO_FILL"
	MediaScalingModeScaleToFit = "SCALE_TO_FIT"
)

/*
 *
 * suggestion
 *
 */

// suggestion -- one of a reply or an action
type Suggestion struct {
	SuggestionDisplay string           `json:"suggestionDisplay,omitempty"`
	Reply             *SuggestedReply  `json:"reply,omitempty"`
	Action            *SuggestedAction `json:"action,omitempty"`
}

// value of 'suggestionDisplay'
const SuggestionDisplayPersistent = "PERSISTENT"

// suggested reply -- sends 'text' back as the user's reply when tapped
// 'postbackData' is returned in the webhook
type SuggestedReply struct {
	Text         string `json:"text,omitempty"`
	PostbackData string `json:"postbackData,omitempty"`
}

// suggested action -- starts an action on the user's device when tapped
// one of the actions is set
// 'postbackData' is returned in the webhook
// 'fallbackUrl' is opened when the device does not support the action
type SuggestedAction struct {
	Text                      string                     `json:"text,omitempty"`
	PostbackData              string                     `json:"postbackData,omitempty"`
	FallbackURL               string                     `json:"fallbackUrl,omitempty"`
	DialAction                *DialAction                `json:"dialAction,omitempty"`
	ViewLocationAction        *ViewLocationAction        `json:"viewLocationAction,omitempty"`
	CreateCalendarEventAction *CreateCalendarEventAction `json:"createCalendarEventAction,omitempty"`
	OpenURLAction             *OpenURLAction             `json:"openUrlAction,omitempty"`
	ShareLocationAction       *ShareLocationAction       `json:"shareLocationAction,omitempty"`
	CopyAction                *CopyAction                `json:"copyAction,omitempty"`
}

// dial a phone number (E.164)
type DialAction struct {
	PhoneNumber string `json:"phoneNumber,omitempty"`
}

// open a location in the map app
// the location is 'latLong', or a search for 'query'
type ViewLocationAction struct {
	LatLong *LatLng `json:"latLong,omitempty"`
	Label   string  `json:"label,omitempty"`
	Query   string  `json:"query,omitempty"`
}

// latitude and longitude
type LatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// create an event in the calendar app
// 'startTime' and 'endTime' are RFC 3339
type CreateCalendarEventAction struct {
	StartTime   string `json:"startTime,omitempty"`
	EndTime     string `json:"endTime,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// open a url
// 'application' WEBVIEW opens it inside the messaging app, at the size
// given by 'webviewViewMode'
type OpenURLAction struct {
	URL             string `json:"url,omitempty"`
	Application     string `json:"application,omitempty"`
	WebviewViewMode string `json:"webviewViewMode,omitempty"`
	Description     string `json:"description,omitempty"`
}

// values of the 'application' of an open url action
const (
	OpenURLApplicationBrowser = "BROWSER"
	OpenURLApplicationWebview = "WEBVIEW"
)

// values of the 'webviewViewMode' of an open url action
const (
	WebviewViewModeFull = "FULL"
	WebviewViewModeHalf = "HALF"
	WebviewViewModeTall = "TALL"
)

// ask the user to share a location
type ShareLocationAction struct{}

// copy a text to the clipboard
type CopyAction struct {
	CopyText *CopyText `json:"copyText,omitempty"`
}
type CopyText struct {
	Text string `json:"text"`
}

/*
 *
 * response
 *
 */

// response type for a message sending request
// the message that was sent, with the fields the provider sets:
// 'name' is "phones/{E.164}/agentMessages/{messageId}" and 'sendTime' is RFC 3339
type SendResponse struct {
	AgentMessage
	Name     string `json:"name"`
	SendTime string `json:"sendTime"`
}
