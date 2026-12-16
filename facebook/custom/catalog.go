package custom

import (
	"encoding/json"

	"github.com/bitaminco/types/facebook"
)

// see: https://developers.facebook.com/documentation/ads-commerce/marketing-api/reference/product-catalog
// response type for getting the list of catalogs
type CatalogsFetchResponse struct {
	Data   []Catalog            `json:"data"`
	Paging *facebook.Pagination `json:"paging"`
}

// Catalog represents a product catalog owned by a business.
// See: https://developers.facebook.com/documentation/ads-commerce/marketing-api/reference/product-catalog
type Catalog struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Vertical     string `json:"vertical"`
	FeedCount    int    `json:"feed_count"`
	ProductCount int    `json:"product_count"`
}

// CatalogCreatePayload is the wire shape for creating a catalog under a business.
// See: POST /{business_id}/owned_product_catalogs
type CatalogCreatePayload struct {
	Name     string `json:"name"`
	Vertical string `json:"vertical,omitempty"`
}

// catalog product list & product item.
// see: https://developers.facebook.com/docs/marketing-api/reference/product-catalog/products/
// see: https://developers.facebook.com/docs/marketing-api/reference/product-item
// response type for getting the list of products from a product catalog
type CatalogProductsFetchResponse struct {
	Data    []CatalogProduct     `json:"data"`
	Paging  *facebook.Pagination `json:"paging"`
	Summary *json.RawMessage     `json:"summary"`
}

// CatalogProduct represents a product item read back from Facebook's catalog.
// See: https://developers.facebook.com/docs/marketing-api/reference/product-item
type CatalogProduct struct {
	FacebookProductID      string   `json:"id"`
	RetailerID             string   `json:"retailer_id"`
	ProductName            string   `json:"name"`
	Description            string   `json:"description"`
	ProductURL             string   `json:"url"`
	ImageURL               string   `json:"image_url"`
	AdditionalImageURLs    []string `json:"additional_image_urls"`
	Price                  string   `json:"price"`
	Currency               string   `json:"currency"`
	SalePrice              string   `json:"sale_price"`
	SalePriceStartDate     string   `json:"sale_price_start_date"`
	SalePriceEndDate       string   `json:"sale_price_end_date"`
	Availability           string   `json:"availability"`
	Inventory              *int     `json:"inventory"`
	Condition              string   `json:"condition"`
	Brand                  string   `json:"brand"`
	Category               string   `json:"category"`
	GTIN                   string   `json:"gtin"`
	ManufacturerPartNumber string   `json:"manufacturer_part_number"`
	Color                  string   `json:"color"`
	Size                   string   `json:"size"`
	Material               string   `json:"material"`
	Pattern                string   `json:"pattern"`
	Gender                 string   `json:"gender"`
	AgeGroup               string   `json:"age_group"`
	ItemGroupID            string   `json:"retailer_product_group_id"`
	CustomLabel0           string   `json:"custom_label_0"`
	CustomLabel1           string   `json:"custom_label_1"`
	CustomLabel2           string   `json:"custom_label_2"`
	CustomLabel3           string   `json:"custom_label_3"`
	CustomLabel4           string   `json:"custom_label_4"`
	ShippingWeightValue    *float64 `json:"shipping_weight_value"`
	ShippingWeightUnit     string   `json:"shipping_weight_unit"`
	Visibility             string   `json:"visibility"`
}

// CatalogProductCreateResponse is returned by Facebook after creating an object (a
// catalog or a catalog product) — the Graph API's create response is always just an id.
type CatalogProductCreateResponse struct {
	ID string `json:"id"`
}
