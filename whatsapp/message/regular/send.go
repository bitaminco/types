package typeswhatsappmessageregular

import (
	"encoding/json"

	components "github.com/bitaminco/types/whatsapp/message/components"
)

// main type to send a normal message via the whatsapp cloud API
type SendRegular components.SendRegular

// new send regular
func NewSendRegular(payload json.RawMessage) (*SendRegular, string, error) {
	var newPayload SendRegular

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
// func assignToSend(payload []byte) (*Send, error) {
// 	var newPayload Send
// 	err := json.Unmarshal(payload, &newPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &newPayload, nil
// }

// // new text
// func NewText(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateText(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new image
// func NewImage(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateImage(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new audio
// func NewAudio(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateAudio(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new video
// func NewVideo(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateVideo(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new document
// func NewDocument(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateDocument(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new sticker
// func NewSticker(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateSticker(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new reaction
// func NewReaction(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateReaction(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new location
// func NewLocation(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateLocation(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new contacts
// func NewContacts(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateContacts(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new interactive list
// func NewInteractiveList(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateInteractiveList(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new interactive reply button
// func NewInteractiveReplyButton(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateInteractiveButton(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new interactive cta url button
// func NewInteractiveCTAURLButton(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateInteractiveCtaUrl(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new interactive location request
// func NewInteractiveLocationRequest(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateInteractiveLocationRequest(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

// // new interactive address
// func NewInteractiveAddress(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	// TODO:
// 	// validatorsendregular.ValidateInteractiveAddress(v, (*validatorsendregular.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the send type
// 	return payload, nil
// }

/*
 *
 * send response
 *
 */

// combined response type for all normal message sending requests
type SendResponse components.SendResponse
