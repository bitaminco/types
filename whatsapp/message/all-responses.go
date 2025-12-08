package messages

import (
	"encoding/json"

	components "github.com/bitaminco/types/whatsapp/message/components"
)

// #
// # responses
// #
type SendResponse components.SendResponse
type CreateTemplateResponse components.CreateTemplateResponse
type SendTemplateResponse components.SendResponse

// #
// # facebook pagination
// #
type FacebookPagination struct {
	Cursors struct {
		Before string `json:"before,omitempty"`
		After  string `json:"after,omitempty"`
	} `json:"cursors,omitempty"`
	Next     string `json:"next,omitempty"`
	Previous string `json:"previous,omitempty"`
}

// #
// # get template list
// #
type GetTemplateListResponse struct {
	WhatsappID      string          `json:"id"`
	Name            string          `json:"name"`
	Language        string          `json:"language"`
	Status          string          `json:"status"`
	Category        string          `json:"category"`
	ParameterFormat string          `json:"parameter_format"`
	Components      json.RawMessage `json:"components"`
}

// #
// # get templates
// #
type GetTemplatesResponse struct {
	Data   []json.RawMessage   `json:"data"`
	Paging *FacebookPagination `json:"paging,omitempty"`
}

// #
// # delete template
// #
type DeleteTemplateResponse struct {
	IsSuccess bool `json:"success"`
}

// #
// # edit template
// #
type EditTemplateResponse struct {
	IsSuccess        bool   `json:"success"`
	WhatsappID       string `json:"id"`
	TemplateName     string `json:"name"`
	TemplateCategory string `json:"category"`
}

// #
// # upload media
// #
type UploadMediaResponse struct {
	ID   string `json:"id,omitempty"`
	Hash string `json:"h,omitempty"`
}

// #
// # get product catalog
// #
type CatalogsResponse struct {
	Data []struct {
		ID   string `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"data"`
	Paging *FacebookPagination `json:"paging,omitempty"`
}

// #
// # get products from product catalog
// #
type CatalogProductsResponse struct {
	Data   []json.RawMessage   `json:"data"`
	Paging *FacebookPagination `json:"paging,omitempty"`
}

// #
// # get catalog product list
// #
type CatalogProductListResponse struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Products json.RawMessage `json:"products"`
}
