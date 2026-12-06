/*
 * types bitamin defines on top of zoho crm
 * (not part of zoho's wire format)
 */

package zoho

// value of the 'Business_Type' field of a lead or an account
// a custom field bitamin adds to the organization's zoho modules
// (see fields.go for how a custom field is created)
type BusinessType string
