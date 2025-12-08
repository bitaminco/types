package typeswhatsappmessagetemplate

import (
	"encoding/json"

	components "github.com/bitaminco/types/whatsapp/message/components"
)

// #
// # main type to send a template message via the whatsapp cloud API
// #
type SendTemplate components.SendTemplate

// new send template
func NewSendTemplate(payload json.RawMessage) (*SendTemplate, string, error) {
	var newPayload SendTemplate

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
// func assignToSendTemplateAndValidate(payload []byte) (*SendTemplate, error) {
// 	var newPayload components.SendTemplate
// 	err := json.Unmarshal(payload, &newPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	stv.ValidateSendTemplate(v, (*stv.SendTemplate)(&newPayload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the payload
// 	return (*SendTemplate)(&newPayload), nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates#text-based
// func NewText(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates#media-based
// func NewMedia(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/auth-otp-template-messages
// func NewAuth(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/catalog-template-messages
// func NewCatalog(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/coupon-templates
// func NewCoupon(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates
// func NewInteractive(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // See: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/limited-time-offer-template-messages
// func NewLimitedTimeOffer(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates#location
// func NewLocation(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates#location
// func NewMediaCardCarousel(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/product-card-carousel-templates
// func NewProductCardCarousel(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/spm-template-messages
// func NewSingleProduct(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

// // see: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/send-message-templates/mpm-template-messages
// func NewMultiProduct(rawPayload []byte) (*SendTemplate, error) {
// 	// assign and validate
// 	payload, err := assignToSendTemplateAndValidate(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// return the payload
// 	return payload, nil
// }

/*
 *
 * send response
 *
 */

// combined response type for all template message sending requests
type SendTemplateResponse components.SendResponse
