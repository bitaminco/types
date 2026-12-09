/*
 * profile of an instagram user who messaged the account
 * GET /<IGSID>?fields=name,username,profile_pic,follower_count,is_verified_user,is_user_follow_business,is_business_follow_user
 *
 * documented with a page token only; the user gives consent by messaging the
 * account or tapping an ice breaker or persistent menu item
 * 'profile_pic' expires after a few days
 *
 * see: https://developers.facebook.com/docs/messenger-platform/instagram/features/user-profile
 */

package instagram

type UserProfile struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Username             string `json:"username"`
	ProfilePic           string `json:"profile_pic"`
	FollowerCount        *int   `json:"follower_count,omitempty"`
	IsVerifiedUser       *bool  `json:"is_verified_user,omitempty"`
	IsUserFollowBusiness *bool  `json:"is_user_follow_business,omitempty"`
	IsBusinessFollowUser *bool  `json:"is_business_follow_user,omitempty"`
}
