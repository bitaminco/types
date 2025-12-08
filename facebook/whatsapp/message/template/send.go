package template

import (
	components "github.com/bitaminco/types/facebook/whatsapp/message/components"
)

// main type to send a template message via the whatsapp cloud API
type TemplateSendRequest components.SendTemplate

// combined response type for all template message sending requests
type TemplateSendResponse components.SendResponse
