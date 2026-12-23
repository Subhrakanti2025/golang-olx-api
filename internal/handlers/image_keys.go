package handlers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxFiles = 10
const fileSize = 5 * 1024 * 1024
const userKey = "user"
const listingKey = "listing"
const convertedImageExt = "jpg"
const PreSignUrlExpiry time.Duration = 15 * time.Minute

var imageExtension = map[string]string{
	"image/png":  "png",
	"image/jpg":  "jpg",
	"image/webp": "webp",
}

func generateImageKey(imageId uuid.UUID) string {
	return fmt.Sprintf("%s.%s", userKey, imageId, convertedImageExt)
}
func generateUploadKey(userId uuid.UUID, imgExt string) string {
	id := uuid.New()
	return fmt.Sprintf("%s/%s/%s.%s", userKey, userId, id, imgExt)
}

func generateImageListingKey(listingId uuid.UUID, imageId uuid.UUID) string {
	return fmt.Sprintf("%s/%s/%s", listingKey, listingId, generateImageKey(imageId))
}

func getImageId(userId uuid.UUID, imageUrl string) (uuid.UUID, string, error) {
	prefix := fmt.Sprintf("%s/%s/", userKey, userId)

	after, ok := strings.CutPrefix(imageUrl, prefix)
	if !ok {
		return uuid.Nil, "", errors.New("invalid image path")
	}

	imageIdString, ext, ok := strings.Cut(after, ".")
	if !ok || !allowedExtension(ext) {
		return uuid.Nil, "", errors.New("invalid image extension")
	}

	imageId, err := uuid.Parse(imageIdString)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("invalid image ID: %w", err)
	}

	return imageId, ext, nil
}

func allowedExtension(imageExt string) bool {
	for _, ext := range imageExtension {
		if ext == imageExt {
			return true
		}
	}

	return false
}
