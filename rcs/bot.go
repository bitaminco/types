/*
 * bot nodes of the rcs platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'rcs'
 * has one of these subtypes, and the matching config
 */

package rcs

import (
	"encoding/json"

	"github.com/bitaminco/types/core"
	"github.com/bitaminco/types/rcs/custom"
	"github.com/bitaminco/types/rcs/message"
)

const (
	NodeSubtypeTrigger                      = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
	NodeSubtypeSendMessage core.NodeSubtype = "send_message"          // config: NodeSendMessageConfig
)

// every subtype an rcs node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeSendMessage,
}

// config of a send_message node -- send a message to the user
// 'message_type' is one of the outgoing types: text, file, rich_card, carousel
// 'message_object' is the content of the message (message.AgentContentMessage);
// it is kept raw as its values may hold store placeholders ("{{store.name}}")
// until the node runs
// 'message_traffic_type' is sent next to the content; when left out, the
// use case of the agent decides
type NodeSendMessageConfig struct {
	MessageType        custom.MessageType         `json:"message_type"`
	MessageObject      json.RawMessage            `json:"message_object"`
	MessageTrafficType message.MessageTrafficType `json:"message_traffic_type,omitempty"`
}
