/*
 * bot nodes of the email platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'email'
 * has one of these subtypes, and the matching config
 */

package email

import (
	"encoding/json"

	"github.com/bitaminco/types/core"
)

const (
	NodeSubtypeTrigger                      = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
	NodeSubtypeSendMessage core.NodeSubtype = "send_message"          // config: NodeSendMessageConfig
)

// every subtype an email node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeSendMessage,
}

// config of a send_message node -- send an email to the user
// 'message_object' is the body of the send request (message.SendRequest)
// without its destination; it is kept raw as its values may hold store
// placeholders ("{{store.name}}") until the node runs
type NodeSendMessageConfig struct {
	MessageObject json.RawMessage `json:"message_object"`
}
