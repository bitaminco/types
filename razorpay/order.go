package razorpay

// razorpay order creation
// reference: https://razorpay.com/docs/api/orders/create/

// OrderCreateRequest is the payload sent to POST /v1/orders.
type OrderCreateRequest struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Receipt  string `json:"receipt"`
}

// Order is the order object Razorpay returns from order creation.
type Order struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Receipt  string `json:"receipt"`
	Status   string `json:"status"`
}
