package handlers

import (
	"fmt"

	"github.com/google/uuid"
)

const MaxFiles = 10
const fileSize = 5 * 1024
const user = "user"

var imageExtension = map[string]string{
	"image/png":  "png",
	"image/jpg":  "jpg",
	"image/webp": "webp",
}

func generateUploadKey(userId uuid.UUID, imgExt string) string {
	id := uuid.NewString()
	return fmt.Sprintf("%s/%s/%s.%s", user, userId, id, imgExt)
}
