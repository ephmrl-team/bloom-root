package client

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"

	thumblib "github.com/galdor/go-thumbhash"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxThumbhashDimension = 100

var thumbhashEncodings = []*base64.Encoding{
	base64.RawStdEncoding,
	base64.StdEncoding,
	base64.RawURLEncoding,
	base64.URLEncoding,
}

func thumbhashNormalize(value string) (string, error) {
	decoded, err := decodeThumbhash(value)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(decoded), nil
}

func decodeThumbhash(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, errors.New("empty thumbhash")
	}
	if len(value) > 64 {
		return nil, errors.New("invalid thumbhash length")
	}
	var decoded []byte
	var err error
	for _, encoding := range thumbhashEncodings {
		decoded, err = encoding.DecodeString(value)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	if len(decoded) < 5 || len(decoded) > 25 {
		return nil, errors.New("invalid thumbhash length")
	}
	var hash thumblib.Hash
	if err := hash.Decode(decoded, &thumblib.DecodingCfg{SaturationBoost: 1.25}); err != nil {
		return nil, err
	}
	return decoded, nil
}

func encodeThumbhashImage(img image.Image) (string, error) {
	bounds := img.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return "", errors.New("invalid image")
	}
	scale := 1.0
	maxDim := srcW
	if srcH > maxDim {
		maxDim = srcH
	}
	if maxDim > maxThumbhashDimension {
		scale = float64(maxThumbhashDimension) / float64(maxDim)
	}
	w := int(math.Round(float64(srcW) * scale))
	h := int(math.Round(float64(srcH) * scale))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w > maxThumbhashDimension {
		w = maxThumbhashDimension
	}
	if h > maxThumbhashDimension {
		h = maxThumbhashDimension
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, bounds, xdraw.Src, nil)
	return base64.StdEncoding.EncodeToString(thumblib.EncodeImage(dst)), nil
}

func encodeThumbhashBytes(data []byte) (string, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", 0, 0, err
	}
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	hash, err := encodeThumbhashImage(img)
	if err != nil {
		return "", 0, 0, err
	}
	return hash, width, height, nil
}

func encodeThumbhashFile(path string) (string, int, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, 0, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return "", 0, 0, err
	}
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	hash, err := encodeThumbhashImage(img)
	if err != nil {
		return "", 0, 0, err
	}
	return hash, width, height, nil
}
