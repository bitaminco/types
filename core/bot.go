/*
 * bot nodes
 * the database stores a node as (type, platform, subtype, config) in 'core.bot_nodes'
 * and leaves the list of subtypes and the shape of 'config' to this module
 * (github.com/bitaminco/database, migrations/00013_core_bots.sql)
 *
 * type = 'platform'  - 'platform' is set; subtypes and config are in the bot.go
 *                      of that platform's directory (whatsapp/bot.go, zoho/bot.go, ...)
 * type = 'condition' - 'platform' is null; subtypes and config are below
 * type = 'operation' - 'platform' is null; subtypes and config are below
 */
package core

import "encoding/json"

// a value of core.bot_node_type
type NodeType string

const (
	NodeTypePlatform  NodeType = "platform"
	NodeTypeCondition NodeType = "condition"
	NodeTypeOperation NodeType = "operation"
)

// a value of core.bot_nodes.subtype
// what the node does within its type (and platform)
type NodeSubtype string

/*
 *
 * trigger
 *
 */

// an entry point into the bot, available on every platform
// (platform / whatsapp / trigger, platform / zoho / trigger, ...)
// config: NodeTriggerConfig
const NodeSubtypeTrigger NodeSubtype = "trigger"

// config of a trigger node
// 'trigger_key' is unique within a bot and a platform (indexed by the database)
// 'payload_example' is an example of the payload that fires the trigger, kept
// for the bot editor to offer its paths; it is not evaluated when the bot runs
type NodeTriggerConfig struct {
	TriggerKey     string          `json:"trigger_key"`
	PayloadExample json.RawMessage `json:"payload_example,omitempty"`
}

/*
 *
 * condition
 *
 */

// subtypes of a condition node
// config: NodeConditionConfig
const (
	NodeSubtypeSessionReplaySequenceCompletion NodeSubtype = "session_replay_sequence_completion"
	NodeSubtypeCodeExecution                   NodeSubtype = "code_execution"
	NodeSubtypeSymbolicEquivalency             NodeSubtype = "symbolic_equivalency"
	NodeSubtypeEquivalency                     NodeSubtype = "equivalency"
	NodeSubtypeExactTextMatch                  NodeSubtype = "exact_text_match"
	NodeSubtypeLocationCheck                   NodeSubtype = "location_check"
	NodeSubtypeBoolean                         NodeSubtype = "boolean"
	NodeSubtypeList                            NodeSubtype = "list"
	NodeSubtypeRange                           NodeSubtype = "range"
	NodeSubtypeTypeCheck                       NodeSubtype = "type_check"
)

// every subtype a condition node can have
var ConditionNodeSubtypes = []NodeSubtype{
	NodeSubtypeSessionReplaySequenceCompletion,
	NodeSubtypeCodeExecution,
	NodeSubtypeSymbolicEquivalency,
	NodeSubtypeEquivalency,
	NodeSubtypeExactTextMatch,
	NodeSubtypeLocationCheck,
	NodeSubtypeBoolean,
	NodeSubtypeList,
	NodeSubtypeRange,
	NodeSubtypeTypeCheck,
}

// config of a condition node
// 'condition' is what the user's reply is checked against; how it is read
// depends on the subtype
type NodeConditionConfig struct {
	Condition string `json:"condition"`
}

/*
 *
 * operation
 *
 */

// subtypes of an operation node
const (
	NodeSubtypeTicket            NodeSubtype = "ticket"             // config: NodeTicketConfig
	NodeSubtypeStoreAction       NodeSubtype = "store_action"       // config: NodeStoreActionConfig
	NodeSubtypeFunction          NodeSubtype = "function"           // config: NodeFunctionConfig
	NodeSubtypeScheduler         NodeSubtype = "scheduler"          // config: NodeSchedulerConfig
	NodeSubtypeFetchUserDetails  NodeSubtype = "fetch_user_details" // config: NodeFetchUserDetailsConfig
	NodeSubtypeGeneratorDocument NodeSubtype = "generator_document" // config: not defined yet
)

// every subtype an operation node can have
var OperationNodeSubtypes = []NodeSubtype{
	NodeSubtypeTicket,
	NodeSubtypeStoreAction,
	NodeSubtypeFunction,
	NodeSubtypeScheduler,
	NodeSubtypeFetchUserDetails,
	NodeSubtypeGeneratorDocument,
}

// how a ticket created by a bot is assigned to an agent
type TicketAssignmentCriteria string

const (
	TicketAssignmentToSpecificAgent                   TicketAssignmentCriteria = "to_specific_agent"
	TicketAssignmentToOnlineAgentWithLeastCount       TicketAssignmentCriteria = "to_online_agent_with_least_count"
	TicketAssignmentToSpecificTeam                    TicketAssignmentCriteria = "to_specific_team"
	TicketAssignmentToOnlineAgentInTeamWithLeastCount TicketAssignmentCriteria = "to_online_agent_in_team_with_least_count"
)

// config of a ticket node -- create a support ticket and assign it
// 'agent_id' is set for to_specific_agent
// 'team_id' is set for to_specific_team and to_online_agent_in_team_with_least_count
type NodeTicketConfig struct {
	AssignmentCriteria TicketAssignmentCriteria `json:"assignment_criteria"`
	AssignmentMessage  string                   `json:"assignment_message"`
	AgentID            string                   `json:"agent_id,omitempty"`
	TeamID             string                   `json:"team_id,omitempty"`
}

// config of a store_action node -- write to the conversation store
// one of two forms:
//  1. path and value: set 'value' at 'path' of the store ("x.y")
//  2. name and function: run the go source in 'function' against the store
type NodeStoreActionConfig struct {
	Path     string          `json:"path,omitempty"`
	Value    json.RawMessage `json:"value,omitempty"`
	Name     string          `json:"name,omitempty"`
	Function string          `json:"function,omitempty"`
}

// config of a function node -- a function of the bot, kept in the node itself
// 'name' is what the function is called in the bot editor
// 'function' is its go source, run against the conversation store when the
// node is reached
type NodeFunctionConfig struct {
	Name     string `json:"name"`
	Function string `json:"function"`
}

// when a scheduler node resumes the bot
type SchedulerMode string

const (
	SchedulerModeIntervalTime SchedulerMode = "interval_time" // now + 'amount' 'unit'
	SchedulerModeFixedTime    SchedulerMode = "fixed_time"    // at 'at'
	SchedulerModeVariableTime SchedulerMode = "variable_time" // at 'timestamp' or 'reference', read from the store
)

// unit of the 'amount' of an interval_time scheduler
// the singular forms are accepted too: second, minute, hour, day
type SchedulerUnit string

const (
	SchedulerUnitSeconds SchedulerUnit = "seconds"
	SchedulerUnitMinutes SchedulerUnit = "minutes"
	SchedulerUnitHours   SchedulerUnit = "hours"
	SchedulerUnitDays    SchedulerUnit = "days"
)

// config of a scheduler node -- park the user and resume the bot later
// interval_time: 'amount' and 'unit'
// fixed_time:    'at' (RFC 3339)
// variable_time: 'timestamp' or 'reference' (for example "{{store.reminder_at}}")
type NodeSchedulerConfig struct {
	Mode      SchedulerMode   `json:"mode"`
	Amount    json.Number     `json:"amount,omitempty"`
	Unit      SchedulerUnit   `json:"unit,omitempty"`
	At        string          `json:"at,omitempty"`
	Timestamp json.RawMessage `json:"timestamp,omitempty"`
	Reference json.RawMessage `json:"reference,omitempty"`
}

// config of a fetch_user_details node -- write the user's profile and
// session counts to the store
// 'path' is where in the store they are written; "fetch_user_details" when empty
type NodeFetchUserDetailsConfig struct {
	Path string `json:"path,omitempty"`
}
