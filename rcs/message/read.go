/*
 * type for telling a user that the agent is typing, or has read a message
 * POST /v1/phones/{E.164}/agentEvents?eventId={uuid}&agentId={agent}
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/phones.agentEvents
 */

package message

// kind of an agent event
type AgentEventType string

const (
	AgentEventTypeIsTyping AgentEventType = "IS_TYPING"
	AgentEventTypeRead     AgentEventType = "READ"
)

// request body (rbm AgentEvent)
// 'messageId' is the id of the user's message, for a READ event
type AgentEventRequest struct {
	EventType    AgentEventType `json:"eventType"`
	RCSMessageID string         `json:"messageId,omitempty"`
}

// response
// the event that was sent, with the fields the provider sets
type AgentEventResponse struct {
	AgentEventRequest
	Name     string `json:"name"`
	SendTime string `json:"sendTime"`
}
