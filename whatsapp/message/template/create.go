package typeswhatsappmessagetemplate

import (
	"encoding/json"

	components "github.com/bitaminco/types/whatsapp/message/components"
)

// #
// # main type to create a template via the whatsapp cloud API
// #
type CreateTemplate components.CreateTemplate

// new create template
func NewCreateTemplate(payload json.RawMessage) (*CreateTemplate, string, error) {
	var newPayload CreateTemplate

	// unmarshal the payload
	err := json.Unmarshal(payload, &newPayload)
	if err != nil {
		return nil, "", err
	}

	// marshal the payload
	templateJSONString, err := json.Marshal(newPayload)
	if err != nil {
		return nil, "", err
	}

	// return the payload
	return &newPayload, string(templateJSONString), nil
}

// // assign the payload and validate
// func assignToCreateTemplateAndValidate(payload []byte) (*CreateTemplate, error) {
// 	var newPayload components.CreateTemplate
// 	err := json.Unmarshal(payload, &newPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	ctv.ValidateCreateTemplate(v, (*ctv.CreateTemplate)(&newPayload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the payload
// 	return (*CreateTemplate)(&newPayload), nil
// }

// // function to create a text template
// func NewText(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // function to create a media template
// func NewMedia(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/authentication-templates
// func NewAuth(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/catalog-templates
// func NewCatalog(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/coupon-templates
// func NewCoupon(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // function to create an interactive template
// func NewInteractive(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/limited-time-offer-templates
// func NewLimitedTimeOffer(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // function to create a location template
// func NewLocation(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/media-card-carousel-templates
// func NewMediaCardCarousel(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/product-card-carousel-templates
// func NewProductCardCarousel(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/spm-templates
// func NewSingleProduct(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates/mpm-templates
// func NewMultiProduct(rawPayload []byte) (*CreateTemplate, error) {
// 	return &CreateTemplate{}, nil
// }

/*
 *
 * create response
 *
 */

// response type for all template message sending requests
type CreateTemplateResponse components.CreateTemplateResponse
