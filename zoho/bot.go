/*
 * bot nodes of the zoho platform
 * a row of core.bot_nodes with type = 'platform' and platform = 'zoho'
 * has one of these subtypes, and the matching config
 *
 * the record a node reads or writes is taken from the conversation store,
 * so only the trigger has a config: the config of every other subtype is {}
 */

package zoho

import "github.com/bitaminco/types/core"

const (
	NodeSubtypeTrigger = core.NodeSubtypeTrigger // config: core.NodeTriggerConfig

	// leads
	NodeSubtypeCreateLead  core.NodeSubtype = "create_lead"
	NodeSubtypeUpdateLead  core.NodeSubtype = "update_lead"
	NodeSubtypeFindLead    core.NodeSubtype = "find_lead"
	NodeSubtypeConvertLead core.NodeSubtype = "convert_lead"

	// contacts
	NodeSubtypeCreateContact core.NodeSubtype = "create_contact"
	NodeSubtypeUpdateContact core.NodeSubtype = "update_contact"
	NodeSubtypeFindContact   core.NodeSubtype = "find_contact"

	// accounts
	NodeSubtypeCreateAccount core.NodeSubtype = "create_account"
	NodeSubtypeUpdateAccount core.NodeSubtype = "update_account"
	NodeSubtypeFindAccount   core.NodeSubtype = "find_account"

	// look for the user as a lead, an account or a contact
	NodeSubtypeFindRecord core.NodeSubtype = "find_record"
)

// every subtype a zoho node can have
var NodeSubtypes = []core.NodeSubtype{
	NodeSubtypeTrigger,
	NodeSubtypeCreateLead,
	NodeSubtypeUpdateLead,
	NodeSubtypeFindLead,
	NodeSubtypeConvertLead,
	NodeSubtypeCreateContact,
	NodeSubtypeUpdateContact,
	NodeSubtypeFindContact,
	NodeSubtypeCreateAccount,
	NodeSubtypeUpdateAccount,
	NodeSubtypeFindAccount,
	NodeSubtypeFindRecord,
}
