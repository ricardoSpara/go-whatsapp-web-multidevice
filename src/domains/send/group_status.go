package send

import "mime/multipart"

// GroupStatusRequest posts a status visible only to the members of one group.
// Supply text, an uploaded image, or a base64 image (with an optional caption).
type GroupStatusRequest struct {
	GroupID     string                `json:"group_id" form:"group_id"`
	Text        string                `json:"text" form:"text"`
	Caption     string                `json:"caption" form:"caption"`
	Image       *multipart.FileHeader `json:"image" form:"image"`
	ImageBase64 string                `json:"image_base64" form:"image_base64"`
}
