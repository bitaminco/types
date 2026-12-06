/*
 * files an rcs agent sends
 * a file is uploaded once, and then sent by its name in the 'uploadedRbmFile'
 * of a message; a file that is public can instead be sent by its url, in the
 * 'contentInfo' of a message, without uploading it
 * see: https://developers.google.com/business-communications/rcs-business-messaging/reference/rest/v1/files/create
 */

package rcs

// type to upload a file
// 'fileUrl' is left out when the file itself is the body of the upload
type MediaUploadRequest struct {
	FileURL      string `json:"fileUrl,omitempty"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
	AgentID      string `json:"agentId"`
}

// file upload response
// 'name' is "files/{id}"
type MediaUploadResponse struct {
	Name string `json:"name"`
}
