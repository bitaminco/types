package messages

// See: https://developers.facebook.com/docs/whatsapp/cloud-api/guides/mark-message-as-read
// {
// 	"messaging_product": "whatsapp",
// 	"status": "read",
// 	"message_id": "MESSAGE_ID"
// }

// type for changing the read status of a user's incoming message
type ReadReceipt struct {
	MessagingProduct  string `json:"messaging_product" validate:"required,eq=whatsapp"`
	Status            string `json:"status" validate:"required,eq=read"`
	WhatsAppMessageID string `json:"message_id" validate:"required"`
}

// // TODO:
// // new read receipt
// func NewReadReceipt(rawPayload []byte) (*Send, error) {
// 	// assign the payload
// 	payload, err := assignToSend(rawPayload)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// validate the payload
// 	v := validator.New()
// 	sv.ValidateReadReceipt(v, (*sv.Send)(payload))
// 	if !v.Valid() {
// 		return nil, internalErrors.ValidationErrors(v.Errors)
// 	}

// 	// return the payload
// 	return payload, nil
// }
