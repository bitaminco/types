/*
 * see: https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/components
 *
 * the combined webhook payload type
 * messages
 * - check in entry.changes.value.messages.type for the type of message
 * - check for status of messages in entry.changes.value.statuses
 * - check for errors (for messages) in entry.changes.value.messages.errors
 * errors
 * - check in entry.changes.value.errors for the errors
 */
package messages

import (
	"encoding/json"

	components "github.com/bitaminco/types/whatsapp/message/components"
)

// webhook payload example
//
//	{
//	    "object": "whatsapp_business_account",
//	    "entry": [{
//	        "id": "WHATSAPP-BUSINESS-ACCOUNT-ID",
//	        "changes": [{
//	            "value": {
//	                "messaging_product": "whatsapp",
//	                "metadata": {
//	                    "display_phone_number": "PHONE-NUMBER",
//	                    "phone_number_id": "PHONE-NUMBER-ID"
//	                },
//	                "contacts": [{...}],
//	                "errors": [{...}],
//	                "messages": [{...}],
//	                "statuses": [{...}]
//	            },
//	            "field": "messages"
//	        }]
//	    }]
//	}
type Webhook struct {
	Object string         `json:"object"`
	Entry  []WebhookEntry `json:"entry"`
}
type WebhookEntry struct {
	WhatsAppBusinessAccountID string                `json:"id"`
	Time                      int64                 `json:"time"`
	Changes                   []WebhookEntryChanges `json:"changes"`
}
type WebhookEntryChanges struct {
	Value *WebhookEntryChangesValue `json:"value"`
	Field string                    `json:"field"`
}
type WebhookEntryChangesValue struct {
	MessagingProduct                 string                                   `json:"messaging_product"`
	Metadata                         *components.WHValueMetadata              `json:"metadata"`
	Contacts                         []components.WHValueContact              `json:"contacts"`
	Messages                         []WebhookEntryChangesValueMessage        `json:"messages"`
	Statuses                         []components.WHValueStatus               `json:"statuses"`
	Errors                           []components.WHValueError                `json:"errors"`
	Event                            string                                   `json:"event"`
	MessageTemplateID                int64                                    `json:"message_template_id"`
	MessageTemplateName              string                                   `json:"message_template_name"`
	MessageTemplateLanguage          string                                   `json:"message_template_language"`
	Reason                           string                                   `json:"reason"`
	MessageTemplateCategory          string                                   `json:"message_template_category"`
	PreviousQualityScore             string                                   `json:"previous_quality_score"`
	NewQualityScore                  string                                   `json:"new_quality_score"`
	DisableInfo                      *components.WHValueTemplateDisableInfo   `json:"disable_info"`
	OtherInfo                        *components.WHValueTemplateOtherInfo     `json:"other_info"`
	RejectionInfo                    *components.WHValueTemplateRejectionInfo `json:"rejection_info"`
	DisplayPhoneNumber               string                                   `json:"display_phone_number"`
	CurrentLimit                     string                                   `json:"current_limit"`
	PreviousCategory                 string                                   `json:"previous_category"`
	NewCategory                      string                                   `json:"new_category"`
	CorrectCategory                  string                                   `json:"correct_category"`
	CategoryUpdateTimestamp          int64                                    `json:"category_update_timestamp"`
	MaxDailyConversationPerPhone     int                                      `json:"max_daily_conversation_per_phone"`
	MaxPhoneNumbersPerBusiness       int                                      `json:"max_phone_numbers_per_business"`
	MaxPhoneNumbersPerWaba           int                                      `json:"max_phone_numbers_per_waba"`
	MaxDailyConversationsPerBusiness json.RawMessage                          `json:"max_daily_conversations_per_business"`
	WabaInfo                         *WabaInfo                                `json:"waba_info"`
	StateSync                        []SMBStateSync                           `json:"state_sync"`
	MessageEchoes                    []WebhookEntryChangesValueMessage        `json:"message_echoes"`
	History                          []HistoryItem                            `json:"history"`
	UserIDUpdate                     []components.WHValueUserIDUpdate         `json:"user_id_update"`
	Standby                          *Standby                                 `json:"standby"`
	Decision                         string                                   `json:"decision"`
	RequestedVerifiedName            string                                   `json:"requested_verified_name"`
	RejectionReason                  string                                   `json:"rejection_reason"`
	RestrictionInfo                  []RestrictionInfo                        `json:"restriction_info"`
	BanInfo                          json.RawMessage                          `json:"ban_info"`
	ViolationInfo                    json.RawMessage                          `json:"violation_info"`
	DisconnectionInfo                json.RawMessage                          `json:"disconnection_info"`
	UserPreferences                  []UserPreference                         `json:"user_preferences"`
	OldLimit                         string                                   `json:"old_limit"`

	// account_alerts
	EntityType string     `json:"entity_type"`
	EntityID   string     `json:"entity_id"`
	AlertInfo  *AlertInfo `json:"alert_info"`

	// account_update
	Country                          string                            `json:"country"`
	PhoneNumber                      string                            `json:"phone_number"`
	AuthInternationalRateEligibility *AuthInternationalRateEligibility `json:"auth_international_rate_eligibility"`
	VolumeTierInfo                   *VolumeTierInfo                   `json:"volume_tier_info"`
	ServicePricingPolicyInfo         *ServicePricingPolicyInfo         `json:"service_pricing_policy_info"`
	PartnerClientCertificationInfo   *PartnerClientCertificationInfo   `json:"partner_client_certification_info"`

	// automatic_events
	AutomaticEvents []AutomaticEvent `json:"automatic_events"`

	// messaging_handovers
	Type          string             `json:"type"`
	Timestamp     string             `json:"timestamp"`
	Sender        *HandoverSender    `json:"sender"`
	Recipient     *HandoverRecipient `json:"recipient"`
	ControlPassed *HandoverControl   `json:"control_passed"`
	ControlTaken  *HandoverControl   `json:"control_taken"`

	// messages, with Meta's summary of the conversation
	ConversationContext *HandoverConversationContext `json:"conversation_context"`

	// messages, on a click or a page view of a marketing message
	UserActions json.RawMessage `json:"user_actions"`

	// business_username_updates
	Username string `json:"username"`
	Context  string `json:"context"`

	// template_correct_category_detection
	Category string `json:"category"`

	// message_template_components_update
	MessageTemplateTitle   string                    `json:"message_template_title"`
	MessageTemplateElement string                    `json:"message_template_element"`
	MessageTemplateFooter  string                    `json:"message_template_footer"`
	MessageTemplateButtons []TemplateComponentButton `json:"message_template_buttons"`

	// message_template_optimization_spec_update
	PricingMode         string                    `json:"pricing_mode"`
	OptimizationSpec    *TemplateOptimizationSpec `json:"optimization_spec"`
	MutationTimestampMS int64                     `json:"mutation_timestamp_ms"`

	// partner_solutions
	SolutionID     string `json:"solution_id"`
	SolutionStatus string `json:"solution_status"`

	// payment_configuration_update
	ConfigurationName string `json:"configuration_name"`
	ProviderName      string `json:"provider_name"`
	ProviderMID       string `json:"provider_mid"`
	Status            string `json:"status"`
	CreatedTimestamp  int64  `json:"created_timestamp"`
	UpdatedTimestamp  int64  `json:"updated_timestamp"`

	// security, only on a pin reset request
	Requester string `json:"requester"`
}
type WebhookEntryChangesValueMessage struct {
	*components.WHValueMessageBase
	Context        *components.WHValueMessageContext     `json:"context"`
	Text           *components.WHValueMessageText        `json:"text"`
	Image          *components.WHValueMessageImage       `json:"image"`
	Audio          *components.WHValueMessageAudio       `json:"audio"`
	Video          *components.WHValueMessageVideo       `json:"video"`
	Document       *components.WHValueMessageDocument    `json:"document"`
	Sticker        *components.WHValueMessageSticker     `json:"sticker"`
	Location       *components.WHValueMessageLocation    `json:"location"`
	Button         *components.WHValueMessageButton      `json:"button"`
	Interactive    *components.WHValueMessageInteractive `json:"interactive"`
	Order          *components.WHValueMessageOrder       `json:"order"`
	Revoke         *components.WHValueMessageRevoke      `json:"revoke"`
	Referral       *components.WHValueMessageReferral    `json:"referral"`
	Reaction       *components.WHValueMessageReaction    `json:"reaction"`
	Identity       *components.WHValueMessageIdentity    `json:"identity"`
	System         *components.WHValueMessageSystem      `json:"system"`
	Unsupported    *components.WHValueMessageUnsupported `json:"unsupported"`
	Contacts       []components.WHValueMessageContact    `json:"contacts"`
	Errors         []components.WHValueMessageError      `json:"errors"`
	HistoryContext *HistoryContext                       `json:"history_context"`
	Edit           *HistoryEdit                          `json:"edit"`
}
type WabaInfo struct {
	WabaID                     *string   `json:"waba_id"`
	PartnerAppID               *string   `json:"partner_app_id"`
	OwnerBusinessID            *string   `json:"owner_business_id"`
	SolutionID                 *string   `json:"solution_id"`
	SolutionPartnerBusinessIDs *[]string `json:"solution_partner_business_ids"`
	AdAccountLinked            *string   `json:"ad_account_linked"`
	AdAccountID                *string   `json:"ad_account_id"` // same id, on some pages of Meta's docs
}
type SMBStateSync struct {
	Type     string                `json:"type"`
	Action   string                `json:"action"`
	Contact  *SMBStateSyncContact  `json:"contact"`
	Metadata *SMBStateSyncMetadata `json:"metadata"`
}
type SMBStateSyncContact struct {
	FullName     string `json:"full_name"`
	FirstName    string `json:"first_name"`
	PhoneNumber  string `json:"phone_number"`   // empty when hidden
	UserID       string `json:"user_id"`        // BSUID
	ParentUserID string `json:"parent_user_id"` // parent BSUID, only if enabled
	Username     string `json:"username"`
}
type SMBStateSyncMetadata struct {
	Timestamp string `json:"timestamp"`
}
type HistoryItem struct {
	Metadata *HistoryMetadata          `json:"metadata"`
	Threads  []HistoryThread           `json:"threads"`
	Errors   []components.WHValueError `json:"errors"`
}
type HistoryMetadata struct {
	Phase      int `json:"phase"`
	ChunkOrder int `json:"chunk_order"`
	Progress   int `json:"progress"`
}

// ID is the customer's phone, empty when it is hidden: see Context.UserID
type HistoryThread struct {
	ID       string                            `json:"id"`
	Context  *HistoryThreadContext             `json:"context"`
	Messages []WebhookEntryChangesValueMessage `json:"messages"`
}
type HistoryThreadContext struct {
	WaID         string `json:"wa_id"`          // empty when hidden
	UserID       string `json:"user_id"`        // BSUID
	ParentUserID string `json:"parent_user_id"` // parent BSUID, only if enabled
	Username     string `json:"username"`
}
type HistoryContext struct {
	Status       string `json:"status"`
	FromMe       bool   `json:"from_me"`
	UserID       string `json:"user_id"`        // BSUID of the customer
	ParentUserID string `json:"parent_user_id"` // parent BSUID, only if enabled
	Username     string `json:"username"`
}
type HistoryEdit struct {
	Message           *HistoryEditMessage `json:"message"`
	OriginalMessageID string              `json:"original_message_id"`
}
type HistoryEditMessage struct {
	Text     *components.WHValueMessageText     `json:"text"`
	Image    *components.WHValueMessageImage    `json:"image"`
	Video    *components.WHValueMessageVideo    `json:"video"`
	Document *components.WHValueMessageDocument `json:"document"`
	Type     string                             `json:"type"`
	Context  *components.WHValueMessageContext  `json:"context"`
}

// standby -- traffic while Meta Business Agent holds thread control
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/standby
type Standby struct {
	Contacts      []components.WHValueContact       `json:"contacts"`
	Messages      []WebhookEntryChangesValueMessage `json:"messages"`
	MessageEchoes []StandbyMessageEcho              `json:"message_echoes"`
	Statuses      []components.WHValueStatus        `json:"statuses"`
}

// agent reply; Message is the raw send request body
type StandbyMessageEcho struct {
	WhatsAppMessageID string          `json:"id"`
	Timestamp         string          `json:"timestamp"`
	Message           json.RawMessage `json:"message"`
}

// account_update ACCOUNT_RESTRICTION
type RestrictionInfo struct {
	RestrictionType string          `json:"restriction_type"`
	Expiration      int64           `json:"expiration"`
	Remediation     json.RawMessage `json:"remediation"`
}

// user_preferences -- marketing_messages stop/resume
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/user_preferences
type UserPreference struct {
	WaID         string `json:"wa_id"`
	UserID       string `json:"user_id"`        // BSUID
	ParentUserID string `json:"parent_user_id"` // parent BSUID, only if enabled
	Detail       string `json:"detail"`
	Category     string `json:"category"`
	Value        string `json:"value"`
	Timestamp    int64  `json:"timestamp"`
}
