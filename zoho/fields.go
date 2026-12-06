/*
 * custom fields of a zoho crm module
 * see: https://www.zoho.com/crm/developer/docs/api/v8/
 */

package zoho

// custom field create request
type CustomFieldCreateRequest struct {
	Fields []CustomFieldDefinition `json:"fields"`
}
type CustomFieldDefinition struct {
	FieldLabel     string                     `json:"field_label"`
	APIName        string                     `json:"api_name"`
	DataType       string                     `json:"data_type"`
	PickListValues []CustomFieldPickListValue `json:"pick_list_values,omitempty"`
	Tooltip        *CustomFieldTooltip        `json:"tooltip,omitempty"`
}
type CustomFieldPickListValue struct {
	DisplayValue   string `json:"display_value"`
	ActualValue    string `json:"actual_value"`
	SequenceNumber int    `json:"sequence_number"`
}
type CustomFieldTooltip struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// custom field create response
type CustomFieldCreateResponse struct {
	Fields []RecordActionStatus `json:"fields"`
}
