/*
 * messenger profile of the account: ice breakers and persistent menu
 *
 * set:    POST   /<INSTAGRAM_ACCOUNT_ID>/messenger_profile  body MessengerProfileRequest
 * remove: DELETE /<INSTAGRAM_ACCOUNT_ID>/messenger_profile  body MessengerProfileDeleteRequest
 * both answer {"result": "success"} (MessengerProfileResponse)
 * read:   GET    /<INSTAGRAM_ACCOUNT_ID>/messenger_profile?platform=instagram&fields=ice_breakers,persistent_menu
 *         answers MessengerProfileGetResponse
 *
 * each list is sent whole: a POST replaces what was set before
 * a tap on an ice breaker or a postback menu item comes back as a
 * messaging_postbacks webhook
 *
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/ice-breakers
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api/persistent-menu
 */

package instagram

// value of 'platform' in every messenger profile request
const MessengerProfilePlatform = "instagram"

// names of the messenger profile fields, for MessengerProfileDeleteRequest
const (
	MessengerProfileFieldIceBreakers    = "ice_breakers"
	MessengerProfileFieldPersistentMenu = "persistent_menu"
)

type MessengerProfileRequest struct {
	Platform       string           `json:"platform"`
	IceBreakers    []IceBreaker     `json:"ice_breakers,omitempty"`
	PersistentMenu []PersistentMenu `json:"persistent_menu,omitempty"`
}

type MessengerProfileDeleteRequest struct {
	Platform string   `json:"platform"`
	Fields   []string `json:"fields"`
}

type MessengerProfileResponse struct {
	Result string `json:"result"`
}

// what is set on the account: 'data' has one item, or none when nothing is set
type MessengerProfileGetResponse struct {
	Data []MessengerProfile `json:"data"`
}
type MessengerProfile struct {
	IceBreakers    []IceBreaker     `json:"ice_breakers,omitempty"`
	PersistentMenu []PersistentMenu `json:"persistent_menu,omitempty"`
}

// ice breakers of one locale
// at most 4 questions; one entry must have the 'default' locale
type IceBreaker struct {
	Locale        string                   `json:"locale"`
	CallToActions []IceBreakerCallToAction `json:"call_to_actions"`
}
type IceBreakerCallToAction struct {
	Question string `json:"question"`
	Payload  string `json:"payload"`
}

// persistent menu of one locale
// one entry must have the 'default' locale; at most 5 items are advised
type PersistentMenu struct {
	Locale        string               `json:"locale"`
	CallToActions []PersistentMenuItem `json:"call_to_actions"`
}

// values of the 'type' of a persistent menu item
const (
	PersistentMenuItemTypePostback = "postback"
	PersistentMenuItemTypeWebURL   = "web_url"
)

// postback: 'payload'; web_url: 'url'
type PersistentMenuItem struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Payload string `json:"payload,omitempty"`
	URL     string `json:"url,omitempty"`
}
