/*
 * bot nodes of the instagram platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'instagram'
 * has one of these subtypes, and the matching config
 */

package instagram

import (
	"encoding/json"

	"github.com/bitaminco/types/core"
)

const (
	NodeSubtypeTrigger                      = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
	NodeSubtypeSendMessage core.NodeSubtype = "send_message"          // config: NodeSendMessageConfig
)

// every subtype an instagram node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeSendMessage,
}

// config of a send_message node -- send a message to the user
// 'message_object' is the 'message' of the send request (message.SendMessage);
// it is kept raw as its values may hold store placeholders ("{{store.name}}")
// until the node runs
type NodeSendMessageConfig struct {
	MessageObject json.RawMessage `json:"message_object"`
}
