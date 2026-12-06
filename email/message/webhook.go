/*
 * what amazon posts to the webhook for email
 * ses does not call a webhook itself: it publishes to an amazon sns topic,
 * and sns posts to the webhook that is subscribed to the topic
 *
 * see: https://docs.aws.amazon.com/sns/latest/dg/http-notification-json.html
 * see: https://docs.aws.amazon.com/sns/latest/dg/http-subscription-confirmation-json.html
 * see: https://docs.aws.amazon.com/ses/latest/dg/event-publishing-retrieving-sns-contents.html
 * see: https://docs.aws.amazon.com/ses/latest/dg/receiving-email-notifications-contents.html
 *
 * - Webhook is the envelope sns posts; for a notification its 'Message'
 *   is the json of an Event or of a Received
 * - Event is what happened to an email that was sent (event publishing of
 *   the configuration set of the email)
 * - Received is an email that was received (receipt rule with an sns action)
 *
 * no need to have 'omitempty' as it applies only to json marshalling
 */
package message

/*
 *
 * envelope
 *
 */

// webhook payload example
//
//	{
//	    "Type": "Notification",
//	    "MessageId": "ID",
//	    "TopicArn": "TOPIC-ARN",
//	    "Message": "JSON-OF-AN-EVENT-OR-OF-A-RECEIVED",
//	    "Timestamp": "TIME",
//	    "SignatureVersion": "1",
//	    "Signature": "SIGNATURE",
//	    "SigningCertURL": "URL",
//	    "UnsubscribeURL": "URL"
//	}
//
// 'Type' is also in the 'x-amz-sns-message-type' header of the request
// 'Token' and 'SubscribeURL' come with a subscription confirmation, which
// is confirmed by a GET of 'SubscribeURL'
// 'Subject' and 'UnsubscribeURL' come with a notification
type Webhook struct {
	Type              string                             `json:"Type"`
	SNSMessageID      string                             `json:"MessageId"`
	TopicArn          string                             `json:"TopicArn"`
	Subject           string                             `json:"Subject"`
	Message           string                             `json:"Message"`
	Timestamp         string                             `json:"Timestamp"`
	SignatureVersion  string                             `json:"SignatureVersion"`
	Signature         string                             `json:"Signature"`
	SigningCertURL    string                             `json:"SigningCertURL"`
	Token             string                             `json:"Token"`
	SubscribeURL      string                             `json:"SubscribeURL"`
	UnsubscribeURL    string                             `json:"UnsubscribeURL"`
	MessageAttributes map[string]WebhookMessageAttribute `json:"MessageAttributes"`
}
type WebhookMessageAttribute struct {
	Type  string `json:"Type"`
	Value string `json:"Value"`
}

// values of the 'Type' of a webhook
const (
	WebhookTypeNotification             = "Notification"
	WebhookTypeSubscriptionConfirmation = "SubscriptionConfirmation"
	WebhookTypeUnsubscribeConfirmation  = "UnsubscribeConfirmation"
)

/*
 *
 * event -- an email that was sent
 *
 */

// what happened to an email that was sent
// 'eventType' tells which of the objects is set
type Event struct {
	EventType     EventType           `json:"eventType"`
	Mail          *Mail               `json:"mail"`
	Bounce        *EventBounce        `json:"bounce"`
	Complaint     *EventComplaint     `json:"complaint"`
	Delivery      *EventDelivery      `json:"delivery"`
	Send          *EventSend          `json:"send"`
	Reject        *EventReject        `json:"reject"`
	Open          *EventOpen          `json:"open"`
	Click         *EventClick         `json:"click"`
	Failure       *EventFailure       `json:"failure"`
	DeliveryDelay *EventDeliveryDelay `json:"deliveryDelay"`
	Subscription  *EventSubscription  `json:"subscription"`
}

// kind of an event
type EventType string

const (
	EventTypeSend             EventType = "Send"              // ses accepted the email: 'send'
	EventTypeDelivery         EventType = "Delivery"          // delivered to the mail server of the recipient: 'delivery'
	EventTypeBounce           EventType = "Bounce"            // rejected by the mail server of the recipient: 'bounce'
	EventTypeComplaint        EventType = "Complaint"         // marked as spam by the recipient: 'complaint'
	EventTypeReject           EventType = "Reject"            // rejected by ses (it held a virus): 'reject'
	EventTypeOpen             EventType = "Open"              // opened by the recipient: 'open'
	EventTypeClick            EventType = "Click"             // a link was clicked by the recipient: 'click'
	EventTypeRenderingFailure EventType = "Rendering Failure" // the template could not be rendered: 'failure'
	EventTypeDeliveryDelay    EventType = "DeliveryDelay"     // not delivered yet, ses keeps trying: 'deliveryDelay'
	EventTypeSubscription     EventType = "Subscription"      // the recipient changed the subscription: 'subscription'
)

/*
 * the email an event or a received notification is about
 * 'timestamp' is ISO 8601, as are the timestamps of the events
 * 'source' is the address the email was sent from
 * 'destination' are the recipients
 * 'tags' are the tags of the email, by name (not set for a received email)
 */
type Mail struct {
	Timestamp        string              `json:"timestamp"`
	SESMessageID     string              `json:"messageId"`
	Source           string              `json:"source"`
	SourceArn        string              `json:"sourceArn"`
	SendingAccountID string              `json:"sendingAccountId"`
	Destination      []string            `json:"destination"`
	HeadersTruncated bool                `json:"headersTruncated"`
	Headers          []MailHeader        `json:"headers"`
	CommonHeaders    *MailCommonHeaders  `json:"commonHeaders"`
	Tags             map[string][]string `json:"tags"`
}
type MailHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// the headers most emails have
// 'messageId' is the Message-ID header of the email
// 'returnPath' and 'date' come with a received email
type MailCommonHeaders struct {
	From       []string `json:"from"`
	To         []string `json:"to"`
	MessageID  string   `json:"messageId"`
	Subject    string   `json:"subject"`
	Date       string   `json:"date"`
	ReturnPath string   `json:"returnPath"`
}

// event - bounce
// bounceType: Permanent (do not send to the address again), Transient, Undetermined
// 'reportingMTA', and the 'action', 'status' and 'diagnosticCode' of a
// recipient, come only when the bounce held a delivery status notification
type EventBounce struct {
	BounceType        string                 `json:"bounceType"`
	BounceSubType     string                 `json:"bounceSubType"`
	BouncedRecipients []EventBounceRecipient `json:"bouncedRecipients"`
	Timestamp         string                 `json:"timestamp"`
	FeedbackID        string                 `json:"feedbackId"`
	ReportingMTA      string                 `json:"reportingMTA"`
}
type EventBounceRecipient struct {
	EmailAddress   string `json:"emailAddress"`
	Action         string `json:"action"`
	Status         string `json:"status"`
	DiagnosticCode string `json:"diagnosticCode"`
}

// values of the 'bounceType' of a bounce
const (
	BounceTypePermanent    = "Permanent"
	BounceTypeTransient    = "Transient"
	BounceTypeUndetermined = "Undetermined"
)

// event - complaint
// complaintFeedbackType: abuse, auth-failure, fraud, not-spam, other, virus
type EventComplaint struct {
	ComplainedRecipients  []EventComplaintRecipient `json:"complainedRecipients"`
	Timestamp             string                    `json:"timestamp"`
	FeedbackID            string                    `json:"feedbackId"`
	ComplaintSubType      string                    `json:"complaintSubType"`
	ComplaintFeedbackType string                    `json:"complaintFeedbackType"`
	UserAgent             string                    `json:"userAgent"`
	ArrivalDate           string                    `json:"arrivalDate"`
}
type EventComplaintRecipient struct {
	EmailAddress string `json:"emailAddress"`
}

// event - delivery
type EventDelivery struct {
	Timestamp            string   `json:"timestamp"`
	ProcessingTimeMillis int64    `json:"processingTimeMillis"`
	Recipients           []string `json:"recipients"`
	SMTPResponse         string   `json:"smtpResponse"`
	ReportingMTA         string   `json:"reportingMTA"`
	RemoteMTAIP          string   `json:"remoteMtaIp"`
}

// event - send
// always empty
type EventSend struct{}

// event - reject
type EventReject struct {
	Reason string `json:"reason"`
}

// event - open
// isBotEvent: Likely, Unlikely
type EventOpen struct {
	IPAddress  string `json:"ipAddress"`
	Timestamp  string `json:"timestamp"`
	UserAgent  string `json:"userAgent"`
	IsBotEvent string `json:"isBotEvent"`
}

// event - click
// 'linkTags' are the tags of the link, by name
// isBotEvent: Likely, Unlikely
type EventClick struct {
	IPAddress  string              `json:"ipAddress"`
	Timestamp  string              `json:"timestamp"`
	UserAgent  string              `json:"userAgent"`
	Link       string              `json:"link"`
	LinkTags   map[string][]string `json:"linkTags"`
	IsBotEvent string              `json:"isBotEvent"`
}

// event - rendering failure
type EventFailure struct {
	TemplateName string `json:"templateName"`
	ErrorMessage string `json:"errorMessage"`
}

// event - delivery delay
// delayType: InternalFailure, General, MailboxFull, SpamDetected,
// RecipientServerError, IPFailure, TransientCommunicationFailure,
// BYOIPHostNameLookupUnavailable, Undetermined, SendingDeferral
// 'expirationTime' is when ses stops trying to deliver the email
type EventDeliveryDelay struct {
	DelayType         string                        `json:"delayType"`
	DelayedRecipients []EventDeliveryDelayRecipient `json:"delayedRecipients"`
	ExpirationTime    string                        `json:"expirationTime"`
	ReportingMTA      string                        `json:"reportingMTA"`
	Timestamp         string                        `json:"timestamp"`
}
type EventDeliveryDelayRecipient struct {
	EmailAddress   string `json:"emailAddress"`
	Status         string `json:"status"`
	DiagnosticCode string `json:"diagnosticCode"`
}

// event - subscription
// the preferences of the recipient before and after the change
type EventSubscription struct {
	ContactList         string                             `json:"contactList"`
	Timestamp           string                             `json:"timestamp"`
	Source              string                             `json:"source"`
	NewTopicPreferences *EventSubscriptionTopicPreferences `json:"newTopicPreferences"`
	OldTopicPreferences *EventSubscriptionTopicPreferences `json:"oldTopicPreferences"`
}
type EventSubscriptionTopicPreferences struct {
	UnsubscribeAll          bool                           `json:"unsubscribeAll"`
	TopicSubscriptionStatus []EventSubscriptionTopicStatus `json:"topicSubscriptionStatus"`
}

// subscriptionStatus: OptIn, OptOut
type EventSubscriptionTopicStatus struct {
	TopicName          string `json:"topicName"`
	SubscriptionStatus string `json:"subscriptionStatus"`
}

/*
 *
 * received -- an email that was received
 *
 */

// an email that was received
// 'notificationType' is always "Received"
// 'content' is the mime message; it comes only when the sns action of the
// receipt rule sent the notification (not when the email was stored in s3)
type Received struct {
	NotificationType string           `json:"notificationType"`
	Mail             *Mail            `json:"mail"`
	Receipt          *ReceivedReceipt `json:"receipt"`
	Content          string           `json:"content"`
}

// value of the 'notificationType' of a received email
const NotificationTypeReceived = "Received"

// received - receipt
// what ses found and did when it received the email
// 'recipients' are the addresses the receipt rule matched
// 'dmarcPolicy' (none, quarantine, reject) comes only when dmarc failed
type ReceivedReceipt struct {
	Timestamp            string                 `json:"timestamp"`
	ProcessingTimeMillis int64                  `json:"processingTimeMillis"`
	Recipients           []string               `json:"recipients"`
	SpamVerdict          *ReceivedVerdict       `json:"spamVerdict"`
	VirusVerdict         *ReceivedVerdict       `json:"virusVerdict"`
	SPFVerdict           *ReceivedVerdict       `json:"spfVerdict"`
	DKIMVerdict          *ReceivedVerdict       `json:"dkimVerdict"`
	DMARCVerdict         *ReceivedVerdict       `json:"dmarcVerdict"`
	DMARCPolicy          string                 `json:"dmarcPolicy"`
	Action               *ReceivedReceiptAction `json:"action"`
}

// receipt - verdict
// status: PASS, FAIL, GRAY, PROCESSING_FAILED
type ReceivedVerdict struct {
	Status string `json:"status"`
}

// values of the 'status' of a verdict
const (
	VerdictStatusPass             = "PASS"
	VerdictStatusFail             = "FAIL"
	VerdictStatusGray             = "GRAY"
	VerdictStatusProcessingFailed = "PROCESSING_FAILED"
)

// receipt - action
// the action of the receipt rule that ran
// type: S3, SNS, Bounce, Lambda, Stop, WorkMail
// s3:       'bucketName' and 'objectKey' (where the email was stored)
// bounce:   'smtpReplyCode', 'statusCode', 'message' and 'sender'
// lambda:   'functionArn' and 'invocationType'
// workmail: 'organizationArn'
type ReceivedReceiptAction struct {
	Type            string `json:"type"`
	TopicArn        string `json:"topicArn"`
	BucketName      string `json:"bucketName"`
	ObjectKey       string `json:"objectKey"`
	SMTPReplyCode   string `json:"smtpReplyCode"`
	StatusCode      string `json:"statusCode"`
	Message         string `json:"message"`
	Sender          string `json:"sender"`
	FunctionArn     string `json:"functionArn"`
	InvocationType  string `json:"invocationType"`
	OrganizationArn string `json:"organizationArn"`
}
