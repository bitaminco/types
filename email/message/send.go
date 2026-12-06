/*
 * send an email
 * POST /v2/email/outbound-emails
 *
 * the provider is amazon ses (api v2)
 * see: https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_SendEmail.html
 *
 * left out: 'ConfigurationOverrides' of the request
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

// main type to send an email via the ses api
// 'FromEmailAddress' must be a verified identity of the ses account
// 'ConfigurationSetName' selects where the events of the email are published
// (see webhook.go)
type SendRequest struct {
	FromEmailAddress                          string                 `json:"FromEmailAddress,omitempty"`
	FromEmailAddressIdentityArn               string                 `json:"FromEmailAddressIdentityArn,omitempty"`
	Destination                               *Destination           `json:"Destination,omitempty"`
	ReplyToAddresses                          []string               `json:"ReplyToAddresses,omitempty"`
	FeedbackForwardingEmailAddress            string                 `json:"FeedbackForwardingEmailAddress,omitempty"`
	FeedbackForwardingEmailAddressIdentityArn string                 `json:"FeedbackForwardingEmailAddressIdentityArn,omitempty"`
	Content                                   *EmailContent          `json:"Content"`
	EmailTags                                 []MessageTag           `json:"EmailTags,omitempty"`
	ConfigurationSetName                      string                 `json:"ConfigurationSetName,omitempty"`
	EndpointID                                string                 `json:"EndpointId,omitempty"`
	TenantName                                string                 `json:"TenantName,omitempty"`
	ListManagementOptions                     *ListManagementOptions `json:"ListManagementOptions,omitempty"`
}

// recipients
type Destination struct {
	ToAddresses  []string `json:"ToAddresses,omitempty"`
	CcAddresses  []string `json:"CcAddresses,omitempty"`
	BccAddresses []string `json:"BccAddresses,omitempty"`
}

/*
 * content of an email
 * one of:
 * simple:   'Simple' - a subject and a body, put together by ses
 * raw:      'Raw' - a complete mime message
 * template: 'Template' - a stored or an inline template, and its data
 */
type EmailContent struct {
	Simple   *Message    `json:"Simple,omitempty"`
	Raw      *RawMessage `json:"Raw,omitempty"`
	Template *Template   `json:"Template,omitempty"`
}

// simple content
// 'Headers' holds up to 15 headers
type Message struct {
	Subject     *Content        `json:"Subject"`
	Body        *Body           `json:"Body"`
	Headers     []MessageHeader `json:"Headers,omitempty"`
	Attachments []Attachment    `json:"Attachments,omitempty"`
}

// body of a simple content -- as html, as text, or as both
type Body struct {
	HTML *Content `json:"Html,omitempty"`
	Text *Content `json:"Text,omitempty"`
}

// a text and its character set ("UTF-8")
type Content struct {
	Data    string `json:"Data"`
	Charset string `json:"Charset,omitempty"`
}

// raw content
// 'Data' is the mime message; it is sent as base64, which is how
// json marshalling writes a []byte
type RawMessage struct {
	Data []byte `json:"Data"`
}

// template content
// the template is one of 'TemplateName' or 'TemplateArn' (a stored template),
// or 'TemplateContent' (an inline template)
// 'TemplateData' is the json of the values of the variables of the template
type Template struct {
	TemplateName    string                `json:"TemplateName,omitempty"`
	TemplateArn     string                `json:"TemplateArn,omitempty"`
	TemplateContent *EmailTemplateContent `json:"TemplateContent,omitempty"`
	TemplateData    string                `json:"TemplateData,omitempty"`
	Headers         []MessageHeader       `json:"Headers,omitempty"`
	Attachments     []Attachment          `json:"Attachments,omitempty"`
}

// inline template
type EmailTemplateContent struct {
	Subject string `json:"Subject,omitempty"`
	HTML    string `json:"Html,omitempty"`
	Text    string `json:"Text,omitempty"`
}

// attachment
// 'RawContent' is the file; it is sent as base64, which is how json
// marshalling writes a []byte
// 'ContentId' is how the html of the email refers to an INLINE attachment
type Attachment struct {
	FileName                string `json:"FileName"`
	RawContent              []byte `json:"RawContent"`
	ContentType             string `json:"ContentType,omitempty"`
	ContentDisposition      string `json:"ContentDisposition,omitempty"`
	ContentDescription      string `json:"ContentDescription,omitempty"`
	ContentID               string `json:"ContentId,omitempty"`
	ContentTransferEncoding string `json:"ContentTransferEncoding,omitempty"`
}

// values of the 'ContentDisposition' of an attachment
const (
	ContentDispositionAttachment = "ATTACHMENT"
	ContentDispositionInline     = "INLINE"
)

// values of the 'ContentTransferEncoding' of an attachment
const (
	ContentTransferEncodingBase64          = "BASE64"
	ContentTransferEncodingQuotedPrintable = "QUOTED_PRINTABLE"
	ContentTransferEncodingSevenBit        = "SEVEN_BIT"
)

// header added to the email
type MessageHeader struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

// tag of the email, returned in the 'tags' of its events
type MessageTag struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

// the contact list (and its topic) the email is sent to
// ses adds the unsubscribe link of the list to the email
type ListManagementOptions struct {
	ContactListName string `json:"ContactListName"`
	TopicName       string `json:"TopicName,omitempty"`
}

/*
 *
 * response
 *
 */

// response object on success
// an email that is accepted is not always sent: see the events in webhook.go
type SendResponse struct {
	SESMessageID string `json:"MessageId"`
}
