/*
 * bot nodes of the whatsapp platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'whatsapp'
 * has one of these subtypes, and the matching config
 */

package whatsapp

import (
	"encoding/json"

	"github.com/bitaminco/types/core"
)

const (
	NodeSubtypeTrigger                       = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
	NodeSubtypeSendMessage  core.NodeSubtype = "send_message"          // config: NodeSendMessageConfig
	NodeSubtypeSendTemplate core.NodeSubtype = "send_template"         // config: NodeSendTemplateConfig
)

// every subtype a whatsapp node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeSendMessage,
	NodeSubtypeSendTemplate,
}

// config of a send_message node -- send a regular message to the user
// 'message_object' is the body of the send request (regular.RegularSendRequest)
// without its recipient; it is kept raw as its values may hold store
// placeholders ("{{store.name}}") until the node runs
type NodeSendMessageConfig struct {
	MessageType   string          `json:"message_type"`
	MessageObject json.RawMessage `json:"message_object"`
}

// config of a send_template node -- send an approved template to the user
// 'template_name' is the name of the template in whatsapp.templates
// 'message_object' is the body of the send request (template.TemplateSendRequest)
// without its recipient; it is kept raw as its values may hold store
// placeholders ("{{store.name}}") until the node runs
type NodeSendTemplateConfig struct {
	MessageType   string          `json:"message_type"`
	TemplateName  string          `json:"template_name"`
	MessageObject json.RawMessage `json:"message_object"`
}
