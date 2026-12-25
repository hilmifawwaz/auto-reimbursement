package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/jpeg"
	"math"
	"path/filepath"
)

// Split at broad horizontal gutters, then narrower gaps between side-by-side slips.
// Sparse margins, column separators and short scanner footers are not receipts.
func split(img *image.Gray, box image.Rectangle, horizontal bool) []image.Rectangle {
	w, h := box.Dx(), box.Dy()
	n, span, gap, minSize := w, h, max(10, img.Rect.Dx()/83), img.Rect.Dx()/6
	if horizontal {
		n, span, gap, minSize = h, w, max(10, h/28), h/5
	}
	counts := make([]int, n)
	for y := 0; y < h; y++ {
		if !horizontal && box.Min.Y+y > img.Rect.Dy()*95/100 {
			break
		}
		row := img.Pix[img.PixOffset(box.Min.X, box.Min.Y+y):]
		for x, v := range row[:w] {
			if v < 175 {
				if horizontal {
					counts[y]++
				} else {
					counts[x]++
				}
			}
		}
	}
	start, last, cut := -1, -1, 0
	var parts []image.Rectangle
	add := func(end int) {
		b := box
		if horizontal {
			b.Min.Y += cut
			b.Max.Y = box.Min.Y + end
		} else {
			b.Min.X += cut
			b.Max.X = box.Min.X + end
		}
		parts = append(parts, b)
		cut = end
	}
	for i, v := range counts {
		if v <= max(1, span/200) {
			continue
		}
		if start < 0 {
			start = i
		}
		if i-last > gap && last-start >= minSize {
			// Require sustained content after a gap, not just a logo or total column.
			lines, end := 0, i
			for j := i; j < n; j++ {
				if counts[j] > max(1, span/200) {
					lines++
					end = j
				}
			}
			if lines >= minSize/6 && end-i >= minSize {
				add((last + i) / 2)
				start = i
			}
		}
		last = i
	}
	add(n)
	return parts
}
func regions(img *image.Gray) []image.Rectangle {
	var out []image.Rectangle
	for _, row := range split(img, img.Rect, true) {
		out = append(out, split(img, row, false)...)
	}
	return out
}

// Estimate a small skew from the concentration of ink along text baselines.
func prepare(img *image.Gray, b image.Rectangle) *image.Gray {
	w, h := b.Dx(), b.Dy()
	var hist [256]int
	var dots []image.Point
	step := max(2, max(w, h)/650)
	for y := 0; y < h; y += step {
		for x := 0; x < w; x += step {
			v := img.GrayAt(x+b.Min.X, y+b.Min.Y).Y
			hist[v]++
			if v < 150 {
				dots = append(dots, image.Pt(x, y))
			}
		}
	}
	lo, hi := 0, 255
	for lo < 120 && hist[lo] < 10 {
		lo++
	}
	for hi > 180 && hist[hi] < 10 {
		hi--
	}
	best, baseline, slope := 0, 0, 0.0
	for k := -12; k <= 12; k++ {
		s := float64(k) * math.Pi / 720
		rows := make([]int, (h+2*w)/step+2)
		for _, p := range dots {
			rows[(p.Y+w+int(float64(p.X)*s))/step]++
		}
		score := 0
		for _, v := range rows {
			score += v * v
		}
		if k == 0 {
			baseline = score
		}
		if score > best {
			best = score
			slope = s
		}
	}
	if best*100 < baseline*115 || len(dots) < 2000 {
		slope = 0
	}
	pad := int(math.Abs(slope)*float64(w)/2) + 2
	out := image.NewGray(image.Rect(0, 0, w, h+2*pad))
	for x := 0; x < w; x++ {
		shift := int(float64(x-w/2) * slope)
		for y := 0; y < h+2*pad; y++ {
			sy := y - pad - shift
			v := 255
			if sy >= 0 && sy < h {
				v = (int(img.GrayAt(b.Min.X+x, b.Min.Y+sy).Y) - lo) * 255 / (hi - lo)
			}
			out.Pix[y*w+x] = byte(max(0, min(255, v)))
		}
	}
	// Sparse full-page scans can have oversized glyphs. Keep the original
	// 300 DPI image for vision and use a smaller raster only for OCR.
	if max(w, h) > 3000 && len(dots)*100 < (w/step)*(h/step) {
		small := image.NewGray(image.Rect(0, 0, max(1, w/2), out.Rect.Dy()/2))
		for i := range small.Pix {
			small.Pix[i] = out.GrayAt((i%small.Stride)*2, (i/small.Stride)*2).Y
		}
		return small
	}
	return out
}

func scan(dir, path string, src Receipt) []Receipt {
	var results []Receipt
	for page := 1; ; page++ {
		img, n := renderPage(path, page)
		if img == nil {
			results = append(results, Receipt{File: src.File, Name: src.Name, Hash: src.Hash, Page: page, State: "manual", Problem: "Halaman gagal dibaca. Periksa file (maks. 10 halaman)."})
		} else {
			for j, box := range regions(img) {
				text, score := recognize(dir, prepare(img, box))
				results = append(results, Receipt{File: src.File, Name: src.Name, Hash: src.Hash, Page: page, Area: j + 1, Box: box, Text: text, Score: score, Method: "OCR", State: "ai"})
			}
		}
		if page >= n {
			break
		}
	}
	return results
}

func (s *Service) preview(id string, r Receipt) (string, error) {
	img, _ := renderPage(filepath.Join(s.dir, id, r.File), max(1, r.Page))
	if img == nil {
		return "", errors.New("Pratinjau tidak tersedia.")
	}
	box := r.Box.Intersect(img.Rect)
	if box.Empty() {
		box = img.Rect
	}
	var b bytes.Buffer
	if e := jpeg.Encode(&b, img.SubImage(box), &jpeg.Options{Quality: 90}); e != nil {
		return "", e
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b.Bytes()), nil
}
func (s *Service) Preview(id string, i int) (string, error) {
	c, e := s.Get(id)
	if e != nil {
		return "", e
	}
	if i < 0 || i >= len(c.Receipts) {
		return "", errors.New("Bukti tidak ditemukan.")
	}
	return s.preview(c.ID, c.Receipts[i])
}
