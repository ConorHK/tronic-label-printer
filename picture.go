package main

import (
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// loadPicture decodes a PNG, JPEG or GIF file.
func loadPicture(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("cannot read the picture %s: %w", path, err)
	}
	return img, nil
}

// renderPicture fits the picture on the label as it reads along the tape, then
// turns it into the one-bit bitmap the printer takes.
func renderPicture(cfg config) (image.Image, error) {
	src, err := loadPicture(cfg.imageFile)
	if err != nil {
		return nil, err
	}
	sb := src.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 {
		return nil, fmt.Errorf("the picture %s is empty", cfg.imageFile)
	}

	maxH := cfg.width
	maxW := int(cfg.labelLenMM * 8)
	if cfg.autoRotate && maxW > 0 && fitScale(sb.Dy(), sb.Dx(), maxW, maxH) > fitScale(sb.Dx(), sb.Dy(), maxW, maxH) {
		src = rotateImage(src, 90)
		sb = src.Bounds()
	}
	w := sb.Dx() * maxH / sb.Dy()
	h := maxH
	if maxW > 0 && w > maxW {
		w, h = maxW, sb.Dy()*maxW/sb.Dx()
	}
	w, h = max(w, 1), max(h, 1)

	// Transparent areas would otherwise turn black, so paint white underneath.
	gray := image.NewRGBA(image.Rect(0, 0, w, h))
	stddraw.Draw(gray, gray.Bounds(), image.White, image.Point{}, stddraw.Src)
	draw.CatmullRom.Scale(gray, gray.Bounds(), src, sb, draw.Over, nil)

	bw := image.NewPaletted(gray.Bounds(), color.Palette{color.White, color.Black})
	if isLineArt(src) {
		stddraw.Draw(bw, bw.Bounds(), gray, image.Point{}, stddraw.Src)
	} else {
		stddraw.FloydSteinberg.Draw(bw, bw.Bounds(), gray, image.Point{})
	}

	img := centerWidth(rotateImage(bw, rasterRotateDeg), cfg.width)
	if cfg.labelLenMM > 0 {
		img = centerHeight(img, int(cfg.labelLenMM*8))
	}
	return img, nil
}

// fitScale is the largest scale at which a w x h picture fits in maxW x maxH.
func fitScale(w, h, maxW, maxH int) float64 {
	return min(float64(maxW)/float64(w), float64(maxH)/float64(h))
}

// pictureName names the -save-image output after the picture file.
func pictureName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base)) + "-label.png"
}

// isLineArt reports whether almost every pixel is near black or near white, as
// in a logo or QR code; dithering those would fray every edge.
func isLineArt(img image.Image) bool {
	b := img.Bounds()
	mid, total := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			l := (299*r + 587*g + 114*bl) / 1000
			if l > 0x2000 && l < 0xe000 {
				mid++
			}
			total++
		}
	}
	return total == 0 || mid*100 < total*3
}
