/*
 * comments on the account's posts, and their moderation
 *
 * reply:          POST   /<IG_COMMENT_ID>/replies          body CommentReplyRequest, answers CommentReplyResponse
 * hide / unhide:  POST   /<IG_COMMENT_ID>?hide=true|false  answers facebook.IsSuccessResponse
 * delete:         DELETE /<IG_COMMENT_ID>                  answers facebook.IsSuccessResponse
 * read:           GET    /<IG_COMMENT_ID>?fields=...       answers Comment
 * comments on/off POST   /<IG_MEDIA_ID>?comment_enabled=true|false answers facebook.IsSuccessResponse
 *
 * a private reply (a message to the author of a comment) is a message with
 * recipient.comment_id, see message/send.go
 *
 * see: https://developers.facebook.com/docs/instagram-platform/comment-moderation
 * see: https://developers.facebook.com/docs/instagram-platform/instagram-graph-api/reference/ig-comment
 */

package instagram

// public reply to a comment
type CommentReplyRequest struct {
	Message string `json:"message"`
}

// id of the reply, itself a comment
type CommentReplyResponse struct {
	ID string `json:"id"`
}

// fields of a comment
// GET /<IG_COMMENT_ID>?fields=id,text,timestamp,like_count,hidden,from,parent_id
type Comment struct {
	ID        string       `json:"id"`
	Text      string       `json:"text"`
	Timestamp string       `json:"timestamp"` // iso 8601
	LikeCount *int         `json:"like_count,omitempty"`
	Hidden    bool         `json:"hidden"`
	From      *CommentFrom `json:"from,omitempty"`
	ParentID  string       `json:"parent_id,omitempty"`
}
type CommentFrom struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}
