package custom

/*
 *
 * media
 *
 */

// type to upload media
// see: https://developers.facebook.com/documentation/business-messaging/whatsapp/business-phone-numbers/media#upload-media
type MediaUploadRequest struct {
	MessagingProduct string `json:"messaging_product"`
	MimeType         string `json:"type"`
	FilePath         string `json:"file"`
}

// media upload response
type MediaUploadResponse struct {
	ID   string `json:"id"`
	Hash string `json:"h"`
}

// media URL response
type MediaURLResponse struct {
	URL string `json:"url"`
}
