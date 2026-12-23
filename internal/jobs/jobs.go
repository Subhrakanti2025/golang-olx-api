package jobs

import (
	"github.com/google/uuid"
)

const KindProcessImage = "process_listing_image"

type ImageSourceObj struct {
	UploadUrl string `json:"upload_url"`
	ObjUrl    string `json:"obj_url"`
}

type ProcessImagePayload struct {
	ListingID uuid.UUID        `json:"listing_id"`
	Sources   []ImageSourceObj `json:"sources"`
}
