package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"testing"
)

func TestScanSample(t *testing.T) {
	path := os.Getenv("NOTA_SAMPLE")
	if path == "" {
		t.Skip("optional local scan")
	}
	for i, want := range []int{5, 4} {
		img, n := renderPage(path, i+1)
		if n != 2 || img == nil {
			t.Fatal("cannot load sample")
		}
		boxes := regions(img)
		t.Log(i+1, boxes)
		if len(boxes) != want {
			t.Errorf("page %d: %d regions", i+1, len(boxes))
		}
		for _, b := range boxes {
			text, score := recognize(os.Getenv("TESSDATA_PREFIX"), prepare(img, b))
			t.Log(i+1, b, score, len(text))
			if text == "" {
				t.Error("empty crop")
			}
		}
	}
}
func TestLayout(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 1000, 1400))
	draw.Draw(img, img.Rect, image.White, image.Point{}, draw.Src)
	for _, x := range []int{100, 550} {
		for _, y := range []int{100, 800} {
			for line := 0; line < 20; line++ {
				draw.Draw(img, image.Rect(x, y+line*22, x+320, y+line*22+6), image.NewUniform(color.Black), image.Point{}, draw.Src)
			}
		}
	}
	if n := len(regions(img)); n != 4 {
		t.Fatalf("found %d", n)
	}
}
