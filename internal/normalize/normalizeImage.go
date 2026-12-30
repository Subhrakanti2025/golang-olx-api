package normalize

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"math"
)

func NormalizeImage(r io.Reader, maxWidth, maxHeight, quality int) ([]byte, error) {
	src, _, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}
	resized := resizeImage(src, maxWidth, maxHeight)
	var buf bytes.Buffer

	imageConVertErr := jpeg.Encode(&buf, resized, &jpeg.Options{
		Quality: quality,
	})

	if imageConVertErr != nil {
		return nil, fmt.Errorf("encode image: %w", err)
	}

	return buf.Bytes(), nil
}

func resizeImage(src image.Image, maxWidth, maxHeight int) image.Image {
	bounds := src.Bounds()

	width := bounds.Dx()
	height := bounds.Dy()

	if width <= maxWidth && height <= maxHeight {
		return src
	}

	scale := math.Min(
		float64(maxWidth)/float64(width),
		float64(maxHeight)/float64(height),
	)

	newWidth := int(math.Round(float64(width) * scale))
	newHeight := int(math.Round(float64(height) * scale))

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	draw.Draw(
		dst,
		dst.Bounds(),
		src,
		bounds.Min,
		draw.Src,
	)

	return dst
}
