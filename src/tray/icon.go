package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// iconSize is the width/height (in px) of the generated tray icon. macOS
// menu bar icons are typically rendered around 16-22px.
const iconSize = 18

// generateIcon renders a simple filled circle as a PNG, to be used as the
// tray icon. It's generated in memory so the project doesn't need to ship
// a binary asset file. The icon is opaque black so it works well as a
// macOS "template image" (SetTemplateIcon adapts it to light/dark mode).
func generateIcon() []byte {
	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))

	center := float64(iconSize) / 2
	radius := center - 2

	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			dx := float64(x) + 0.5 - center
			dy := float64(y) + 0.5 - center
			if math.Hypot(dx, dy) <= radius {
				img.Set(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 0})
			}
		}
	}

	var buf bytes.Buffer
	// Encoding errors are only possible for unsupported image types, which
	// can't happen for an in-memory image.RGBA, so it's safe to ignore.
	_ = png.Encode(&buf, img)

	return buf.Bytes()
}
