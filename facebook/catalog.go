package facebook

import "encoding/json"

// see: https://developers.facebook.com/docs/marketing-api/reference/product-catalog#Reading
// currently we only consume 'id' and 'name' from the response
// response type for getting the list of catalogs
type CatalogsFetchResponse struct {
	Data   []Catalog   `json:"data"`
	Paging *Pagination `json:"paging"`
}
type Catalog struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// catalogproduct list: https://developers.facebook.com/docs/marketing-api/reference/product-catalog/products/
// catalog product item: https://developers.facebook.com/docs/marketing-api/reference/product-item
// response type for getting the list of products from a product catalog
type CatalogProductsFetchResponse struct {
	Data    []CatalogProduct `json:"data"`
	Paging  *Pagination      `json:"paging"`
	Summary *json.RawMessage `json:"summary"`
}

// ProductItemDetails represents a product item from the Facebook Marketing API product catalog.
// See: https://developers.facebook.com/docs/marketing-api/reference/product-item
type CatalogProduct struct {
	FacebookProductID string `json:"id"`
	RetailerID        string `json:"retailer_id"`
	ProductName       string `json:"name"`
	ProductURL        string `json:"url"`
	Description       string `json:"description"`
	ImageURL          string `json:"image_url"`
}
