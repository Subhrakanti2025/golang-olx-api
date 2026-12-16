package handlers

type File struct {
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
}
type UserFiles struct {
	Files []File `json:"file"`
}

type PreSignUrl struct {
}
