package handlers

import (
	"fmt"
	"time"
	"uuid"
)

const MaxFiles = 10
const fileSize = 5 * 1024 * 1024
const user = "user"
const PreSignUrlExpiry time.Duration = 15 * time.Minute

var imageExtension = map[string]string{
	"image/png":  "png",
	"image/jpg":  "jpg",
	"image/webp": "webp",
}

func generateUploadKey(userId uuid.UUID, imgExt string) string {
	id := uuid.New()
	return fmt.Sprintf("%s/%s/%s.%s", user, userId, id, imgExt)
}
