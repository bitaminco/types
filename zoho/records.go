/*
 * records of a zoho crm module (leads, accounts, contacts)
 * see: https://www.zoho.com/crm/developer/docs/api/v8/
 */

package zoho

import "github.com/bitaminco/types/zoho/custom"

// record write request
type RecordWriteRequest[T any] struct {
	Data []T `json:"data"`
}

// records response
type RecordsResponse[T any] struct {
	Data []T        `json:"data"`
	Info Pagination `json:"info"`
}

// record action status
type RecordActionStatus struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Status  string         `json:"status"`
	Details map[string]any `json:"details"`
}

// owner
type Owner struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"Name,omitempty"`
	Email string `json:"Email,omitempty"`
}

// lead record
type LeadRecord struct {
	ID           string              `json:"id,omitempty"`
	FirstName    string              `json:"First_Name,omitempty"`
	LastName     string              `json:"Last_Name,omitempty"`
	Email        string              `json:"Email,omitempty"`
	Phone        string              `json:"Phone,omitempty"`
	Company      string              `json:"Company,omitempty"`
	Owner        *Owner              `json:"Owner,omitempty"`
	BusinessType custom.BusinessType `json:"Business_Type,omitempty"`
}

// account record
type AccountRecord struct {
	ID           string              `json:"id,omitempty"`
	AccountName  string              `json:"Account_Name,omitempty"`
	Phone        string              `json:"Phone,omitempty"`
	Website      string              `json:"Website,omitempty"`
	Industry     string              `json:"Industry,omitempty"`
	Owner        *Owner              `json:"Owner,omitempty"`
	BusinessType custom.BusinessType `json:"Business_Type,omitempty"`
}

// convert lead request
type ConvertLeadRequest struct {
	Data []ConvertLeadData `json:"data"`
}
type ConvertLeadData struct {
	Overwrite       bool `json:"overwrite"`
	NotifyLeadOwner bool `json:"notify_lead_owner,omitempty"`
	NotifyNewEntity bool `json:"notify_new_entity_owner,omitempty"`
}
