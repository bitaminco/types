package custom

// LeadType identifies the kind of IndiaMART lead that triggers a bot node.
type LeadType string

const (
	LeadTypeDirectEnquiries   LeadType = "direct_enquiries"   // QUERY_TYPE W
	LeadTypeBuyLeads          LeadType = "buy_leads"          // QUERY_TYPE B
	LeadTypePNSCalls          LeadType = "pns_calls"          // QUERY_TYPE P
	LeadTypeCatalogViews      LeadType = "catalog_views"      // QUERY_TYPE BIZ
	LeadTypeWhatsappEnquiries LeadType = "whatsapp_enquiries" // QUERY_TYPE WA
	LeadTypeUnknown           LeadType = "unknown"            // any other QUERY_TYPE, or an invalid webhook
)
