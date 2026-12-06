/*
 * bot nodes of the razorpay platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'razorpay'
 * has one of these subtypes, and the matching config
 */

package razorpay

import "github.com/bitaminco/types/core"

const (
	// the trigger key is the webhook event: see the WebhookEvent constants in webhook.go
	NodeSubtypeTrigger                      = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
	NodeSubtypeCreateOrder core.NodeSubtype = "create_order"          // config: NodeCreateOrderConfig
)

// every subtype a razorpay node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeCreateOrder,
}

// config of a create_order node -- create an order for the user to pay
// the fields are those of OrderCreateRequest; they are kept as text as
// they may hold store placeholders ("{{store.cart.total}}") until the node runs
// 'amount' is in the smallest unit of the currency (paise for INR)
// 'path' is where in the store the created order is written
type NodeCreateOrderConfig struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Receipt  string `json:"receipt,omitempty"`
	Path     string `json:"path,omitempty"`
}
