package phones

// type to upload media
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/business-phone-numbers/media#upload-media
type MediaUploadRequest struct {
	MessagingProduct string `json:"messaging_product"`
	MimeType         string `json:"type"`
	FilePath         string `json:"file"`
}

type MediaUploadResponse struct {
	ID   string `json:"id"`
	Hash string `json:"h,omitempty"`
}
