/*
 * types bitamin defines on top of indiamart
 * (not part of indiamart's wire format)
 */

package indiamart

// the kind of lead a webhook carries
// bitamin's name for the 'QUERY_TYPE' code of the lead (see the QueryType
// constants in webhook.go); it is the trigger key of an indiamart trigger node
type LeadType string

const (
	LeadTypeDirectEnquiries   LeadType = "direct_enquiries"   // QUERY_TYPE W
	LeadTypeBuyLeads          LeadType = "buy_leads"          // QUERY_TYPE B
	LeadTypePNSCalls          LeadType = "pns_calls"          // QUERY_TYPE P
	LeadTypeCatalogViews      LeadType = "catalog_views"      // QUERY_TYPE BIZ
	LeadTypeWhatsappEnquiries LeadType = "whatsapp_enquiries" // QUERY_TYPE WA
	LeadTypeUnknown           LeadType = "unknown"            // any other QUERY_TYPE, or an invalid webhook
)
