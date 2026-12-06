package razorpay

// razorpay webhook payload example
// reference: https://razorpay.com/docs/webhooks/payloads/payments/

// value of Webhook.Event for the payment events bitamin handles
const (
	WebhookEventPaymentCaptured = "payment.captured"
	WebhookEventPaymentFailed   = "payment.failed"
)

// Webhook is the payload Razorpay POSTs for a payment event, verified against
// the X-Razorpay-Signature header before use.
type Webhook struct {
	Event   string         `json:"event"`
	Payload WebhookPayload `json:"payload"`
}

// WebhookPayload carries the entity for a payment.* event.
type WebhookPayload struct {
	Payment WebhookPayment `json:"payment"`
}

// WebhookPayment wraps the payment entity.
type WebhookPayment struct {
	Entity PaymentEntity `json:"entity"`
}

// PaymentEntity is the payment object embedded in payment.* webhook events —
// only the fields callers actually need.
type PaymentEntity struct {
	ID      string `json:"id"`
	OrderID string `json:"order_id"`
}
