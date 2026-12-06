/*
 * what the rcs client of a phone number supports
 * GET /v1/phones/{E.164}/capabilities
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/phones/getCapabilities
 */

package rcs

// an rcs feature a phone number supports
type Feature string

const (
	FeatureRichCardStandalone        Feature = "RICHCARD_STANDALONE"
	FeatureRichCardCarousel          Feature = "RICHCARD_CAROUSEL"
	FeatureActionCreateCalendarEvent Feature = "ACTION_CREATE_CALENDAR_EVENT"
	FeatureActionDial                Feature = "ACTION_DIAL"
	FeatureActionOpenURL             Feature = "ACTION_OPEN_URL"
	FeatureActionShareLocation       Feature = "ACTION_SHARE_LOCATION"
	FeatureActionViewLocation        Feature = "ACTION_VIEW_LOCATION"
	FeatureActionOpenURLInWebview    Feature = "ACTION_OPEN_URL_IN_WEBVIEW"
	FeatureActionCopy                Feature = "ACTION_COPY"
)

// capabilities response
type CapabilitiesResponse struct {
	Features []Feature `json:"features"`
}
