package regular

import (
	components "github.com/bitaminco/types/facebook/whatsapp/message/components"
)

// main type to send a normal message via the whatsapp cloud API
type RegularSendRequest components.SendRegular

// combined response type for all normal message sending requests
type RegularSendResponse components.SendResponse
