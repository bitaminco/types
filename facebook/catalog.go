package facebook

import "encoding/json"

// see: https://developers.facebook.com/docs/marketing-api/reference/product-catalog#Reading
// currently we only consume 'id' and 'name' from the response
// response type for getting the list of catalogs
type CatalogsFetchResponse struct {
	Data   []CatalogsFetchData `json:"data"`
	Paging *Pagination         `json:"paging,omitempty"`
}
type CatalogsFetchData struct {
	ID       string          `json:"id,omitempty"`
	Name     string          `json:"name,omitempty"`
	Products json.RawMessage `json:"products,omitempty"`
}

// catalogproduct list: https://developers.facebook.com/docs/marketing-api/reference/product-catalog/products/
// catalog product item: https://developers.facebook.com/docs/marketing-api/reference/product-item
// response type for getting the list of products from a product catalog
type CatalogProductListFetchResponse struct {
	Data    []json.RawMessage `json:"data"`
	Paging  *Pagination       `json:"paging,omitempty"`
	Summary *json.RawMessage  `json:"summary,omitempty"`
}
