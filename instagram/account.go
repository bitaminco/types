/*
 * the instagram professional accounts of a client, and their webhook subscription
 * reached on graph.facebook.com with the client's business integration system
 * user token (instagram api with unified login)
 *
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-api-with-unified-login/get-started
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-graph-api/reference/ig-user
 * see: https://developers.facebook.com/docs/instagram-platform/webhooks/setup
 */

package instagram

// business of the token
// GET /me?fields=client_business_id
// 'id' is the app-scoped id of the business integration system user, not an
// instagram account
type MeResponse struct {
	ID               string `json:"id"`
	ClientBusinessID string `json:"client_business_id"`
}

// instagram accounts the client shared at login
// GET /me/assigned_instagram_accounts
// each 'id' is the instagram professional account id used in request paths,
// and sent as entry[].id in webhooks
type AssignedAccountsResponse struct {
	Data   []AssignedAccount `json:"data"`
	Paging *Pagination       `json:"paging,omitempty"`
}
type AssignedAccount struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// fields of an instagram professional account
// GET /<INSTAGRAM_ACCOUNT_ID>?fields=id,username,name,profile_picture_url
type Account struct {
	ID                string `json:"id"`
	Username          string `json:"username"`
	Name              string `json:"name"`
	ProfilePictureURL string `json:"profile_picture_url"`
}

// webhook fields an account is subscribed to
// POST /<INSTAGRAM_ACCOUNT_ID>/subscribed_apps?subscribed_fields=<comma separated>
// DELETE /<INSTAGRAM_ACCOUNT_ID>/subscribed_apps
// both answer facebook.IsSuccessResponse
const (
	SubscribedFieldMessages           = "messages"
	SubscribedFieldMessageReactions   = "message_reactions"
	SubscribedFieldMessagingPostbacks = "messaging_postbacks"
	SubscribedFieldMessagingReferral  = "messaging_referral"
	SubscribedFieldMessagingSeen      = "messaging_seen"
	SubscribedFieldComments           = "comments"
	SubscribedFieldLiveComments       = "live_comments"
	SubscribedFieldMentions           = "mentions"
)
