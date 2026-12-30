package mediautil

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/deepteams/webp"
	xdraw "golang.org/x/image/draw"
)

const (
	DefaultMaxSide   = 512
	DefaultQuality   = 60
	WallpaperMaxSide = 1920
	WallpaperQuality = 85
	maxPixels        = 16_000_000
)

func CompressImage(data []byte, maxSide, quality int) ([]byte, string, error) {
	if len(data) == 0 {
		return nil, "", fmt.Errorf("image data is empty")
	}
	if maxSide <= 0 {
		return nil, "", fmt.Errorf("invalid max side")
	}
	if quality < 1 || quality > 100 {
		return nil, "", fmt.Errorf("invalid webp quality")
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, "", fmt.Errorf("invalid image dimensions")
	}
	if int64(config.Width) > maxPixels/int64(config.Height) {
		return nil, "", fmt.Errorf("image dimensions too large")
	}

	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}

	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, "", fmt.Errorf("invalid image dimensions")
	}

	targetWidth := width
	targetHeight := height
	if width > maxSide || height > maxSide {
		if width >= height {
			targetWidth = maxSide
			targetHeight = int(math.Round(float64(height) * float64(maxSide) / float64(width)))
		} else {
			targetHeight = maxSide
			targetWidth = int(math.Round(float64(width) * float64(maxSide) / float64(height)))
		}
		if targetWidth < 1 {
			targetWidth = 1
		}
		if targetHeight < 1 {
			targetHeight = 1
		}
	}

	destination := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	draw.Draw(destination, destination.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	if targetWidth == width && targetHeight == height {
		draw.Draw(destination, destination.Bounds(), source, bounds.Min, draw.Over)
	} else {
		xdraw.CatmullRom.Scale(destination, destination.Bounds(), source, bounds, draw.Over, nil)
	}

	var buffer bytes.Buffer
	if err := webp.Encode(&buffer, destination, &webp.EncoderOptions{
		Quality: float32(quality),
		Method:  4,
	}); err != nil {
		return nil, "", err
	}
	return buffer.Bytes(), "image/webp", nil
}
