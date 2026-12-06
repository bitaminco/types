package indiamart

// indiamart webhook payload example
// reference: https://help.indiamart.com/knowledge-base/integration-of-indiamarts-lead-manager-crm-push-api-with-third-party-crms-real-time-push-of-leads/

// indiamart webhook
type Webhook struct {
	Code     int       `json:"CODE"`
	Status   string    `json:"STATUS"`
	Response *Response `json:"RESPONSE"`
}

// value of Response.QueryType: the kind of lead
const (
	QueryTypeDirectEnquiry   = "W"
	QueryTypeBuyLead         = "B"
	QueryTypePNSCall         = "P"
	QueryTypeCatalogView     = "BIZ"
	QueryTypeWhatsappEnquiry = "WA"
)

// response
type Response struct {
	UniqueQueryID    string `json:"UNIQUE_QUERY_ID"`
	QueryType        string `json:"QUERY_TYPE"`
	QueryTime        string `json:"QUERY_TIME"`
	SenderName       string `json:"SENDER_NAME"`
	SenderMobile     string `json:"SENDER_MOBILE"`
	SenderEmail      string `json:"SENDER_EMAIL"`
	Subject          string `json:"SUBJECT"`
	SenderCompany    string `json:"SENDER_COMPANY"`
	SenderAddress    string `json:"SENDER_ADDRESS"`
	SenderCity       string `json:"SENDER_CITY"`
	SenderState      string `json:"SENDER_STATE"`
	SenderPincode    string `json:"SENDER_PINCODE"`
	SenderCountryISO string `json:"SENDER_COUNTRY_ISO"`
	SenderMobileAlt  string `json:"SENDER_MOBILE_ALT"`
	SenderPhone      string `json:"SENDER_PHONE"`
	SenderPhoneAlt   string `json:"SENDER_PHONE_ALT"`
	SenderEmailAlt   string `json:"SENDER_EMAIL_ALT"`
	QueryProductName string `json:"QUERY_PRODUCT_NAME"`
	QueryMessage     string `json:"QUERY_MESSAGE"`
	QueryMcatName    string `json:"QUERY_MCAT_NAME"`
	CallDuration     string `json:"CALL_DURATION"`
	ReceiverMobile   string `json:"RECEIVER_MOBILE"`
}
