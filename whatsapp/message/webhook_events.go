/*
 * webhook payloads of fields other than messages
 * json.RawMessage is used where Meta's table and sample disagree on the type
 */
package messages

import "encoding/json"

// field account_alerts
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/account_alerts
type AlertInfo struct {
	AlertSeverity    string `json:"alert_severity"`
	AlertStatus      string `json:"alert_status"`
	AlertType        string `json:"alert_type"`
	AlertDescription string `json:"alert_description"`
}

/*
 * field account_update
 * see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/account_update
 */
// event AUTH_INTL_PRICE_ELIGIBILITY_UPDATE
type AuthInternationalRateEligibility struct {
	StartTime          int64                                   `json:"start_time"`
	ExceptionCountries []AuthInternationalRateExceptionCountry `json:"exception_countries"`
}
type AuthInternationalRateExceptionCountry struct {
	CountryCode string `json:"country_code"`
	StartTime   int64  `json:"start_time"`
}

// event VOLUME_BASED_PRICING_TIER_UPDATE
type VolumeTierInfo struct {
	TierUpdateTime  int64  `json:"tier_update_time"`
	PricingCategory string `json:"pricing_category"`
	Tier            string `json:"tier"`
	EffectiveMonth  string `json:"effective_month"`
	Region          string `json:"region"`
}

// event SERVICE_PRICING_POLICY_UPDATE
type ServicePricingPolicyInfo struct {
	Policy        string `json:"policy"`
	EffectiveTime int64  `json:"effective_time"`
}

// event PARTNER_CLIENT_CERTIFICATION_STATUS_UPDATE
type PartnerClientCertificationInfo struct {
	ClientBusinessID string   `json:"client_business_id"`
	Status           string   `json:"status"`
	RejectionReasons []string `json:"rejection_reasons"`
}

// field automatic_events: LeadSubmitted or Purchase on a click-to-whatsapp thread
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/automatic_events
type AutomaticEvent struct {
	ID         string                    `json:"id"`
	EventName  string                    `json:"event_name"`
	Timestamp  int64                     `json:"timestamp"`
	CTWACLID   string                    `json:"ctwa_clid"`
	CustomData *AutomaticEventCustomData `json:"custom_data"` // Purchase only
}
type AutomaticEventCustomData struct {
	Currency string          `json:"currency"`
	Value    json.RawMessage `json:"value"` // string in the table, number in the sample
}

// field messaging_handovers: type is control_passed or control_taken
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/messaging-handovers
type HandoverSender struct {
	PhoneNumber string `json:"phone_number"`
	UserID      string `json:"user_id"` // BSUID
}
type HandoverRecipient struct {
	PhoneNumberID      string `json:"phone_number_id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
}
type HandoverControl struct {
	PreviousOwnerRole    string                       `json:"previous_owner_role"`
	NewOwnerRole         string                       `json:"new_owner_role"`
	Metadata             string                       `json:"metadata"`
	ConversationContext  *HandoverConversationContext `json:"conversation_context"`    // control_passed only
	PreviousOwnerAppID   json.RawMessage              `json:"previous_owner_app_id"`   // deprecated
	PreviousOwnerAppRole string                       `json:"previous_owner_app_role"` // deprecated
	NewOwnerAppID        json.RawMessage              `json:"new_owner_app_id"`        // deprecated
}
type HandoverConversationContext struct {
	Type    string                  `json:"type"`
	Summary *HandoverContextSummary `json:"summary"`
}
type HandoverContextSummary struct {
	Text string `json:"text"`
}

// field message_template_components_update
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/message_template_components_update
type TemplateComponentButton struct {
	Type        string `json:"message_template_button_type"`
	Text        string `json:"message_template_button_text"`
	URL         string `json:"message_template_button_url"`
	PhoneNumber string `json:"message_template_button_phone_number"`
}

// field message_template_optimization_spec_update: only with pricing_mode max_price
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/message_template_optimization_spec_update
type TemplateOptimizationSpec struct {
	BidAmount                     int64                          `json:"bid_amount"`
	BidStrategy                   string                         `json:"bid_strategy"`
	BidCountryMultiplierOverrides []TemplateBidCountryMultiplier `json:"bid_country_multiplier_overrides"`
}
type TemplateBidCountryMultiplier struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}
