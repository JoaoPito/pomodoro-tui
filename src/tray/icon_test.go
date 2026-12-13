package tray

import (
	"bytes"
	"image/png"
	"testing"
)

func TestGenerateIcon_ReturnsValidPNG(t *testing.T) {
	data := generateIcon()

	if len(data) == 0 {
		t.Fatal("expected non-empty icon data")
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("expected valid PNG, got decode error: %v", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() != iconSize || bounds.Dy() != iconSize {
		t.Errorf("expected icon size %dx%d, got %dx%d", iconSize, iconSize, bounds.Dx(), bounds.Dy())
	}
}
