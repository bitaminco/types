/*
 * bot nodes of the indiamart platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'indiamart'
 * has one of these subtypes, and the matching config
 */

package indiamart

import "github.com/bitaminco/types/core"

const (
	// The trigger key is a custom.LeadType.
	NodeSubtypeTrigger = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig
)

// every subtype an indiamart node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
}
