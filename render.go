package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand"
	"os"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/math/fixed"
)

const (
	width, height = 2400, 1400
	cell          = 4 // collision grid resolution in pixels
	maxFont       = 320.0
	minFont       = 14.0
)

var palette = []color.RGBA{
	{0x1f, 0x4e, 0x79, 0xff}, {0x2e, 0x86, 0xab, 0xff}, {0xe0, 0x7a, 0x1f, 0xff},
	{0x3b, 0x8e, 0x5a, 0xff}, {0xa2, 0x3b, 0x72, 0xff}, {0x5c, 0x4d, 0x7d, 0xff},
}

type grid struct {
	w, h int
	occ  []bool
	sum  []int // summed-area table of occ, (w+1)*(h+1), for O(1) empty-box checks
}

func newGrid(w, h int) *grid {
	g := &grid{w: w, h: h, occ: make([]bool, w*h), sum: make([]int, (w+1)*(h+1))}
	return g
}

func (g *grid) rebuild() {
	for y := 0; y < g.h; y++ {
		row := 0
		for x := 0; x < g.w; x++ {
			if g.occ[y*g.w+x] {
				row++
			}
			g.sum[(y+1)*(g.w+1)+x+1] = g.sum[y*(g.w+1)+x+1] + row
		}
	}
}

func (g *grid) boxEmpty(x, y, w, h int) bool {
	W := g.w + 1
	return g.sum[(y+h)*W+x+w]-g.sum[y*W+x+w]-g.sum[(y+h)*W+x]+g.sum[y*W+x] == 0
}

// glyph renders word at size, cropped tight, rotated by quarter turns (0, 1 = 90 CCW, 3 = 90 CW).
func glyph(f *truetype.Font, word string, size float64, quarter int, col color.RGBA) *image.RGBA {
	face := truetype.NewFace(f, &truetype.Options{Size: size, DPI: 72, Hinting: font.HintingNone})
	defer face.Close()
	m := face.Metrics()
	adv := font.MeasureString(face, word).Ceil()
	h := (m.Ascent + m.Descent).Ceil()
	src := image.NewRGBA(image.Rect(0, 0, adv+4, h+4))
	d := &font.Drawer{Dst: src, Src: image.NewUniform(col), Face: face, Dot: fixed.P(2, 2+m.Ascent.Ceil())}
	d.DrawString(word)
	src = crop(src)
	if quarter == 0 {
		return src
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if quarter == 1 { // CCW: reads bottom to top
				dst.SetRGBA(y, b.Dx()-1-x, src.RGBAAt(x, y))
			} else { // CW: reads top to bottom
				dst.SetRGBA(b.Dy()-1-y, x, src.RGBAAt(x, y))
			}
		}
	}
	return dst
}

func crop(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, -1, -1
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if img.RGBAAt(x, y).A > 0 {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, maxX-minX+1, maxY-minY+1))
	draw.Draw(out, out.Bounds(), img, image.Pt(minX, minY), draw.Src)
	return out
}

// cellMask marks each collision cell the glyph touches, dilated by one cell for a gap.
func cellMask(img *image.RGBA) (mask []bool, cw, ch int) {
	b := img.Bounds()
	cw, ch = (b.Dx()+cell-1)/cell+2, (b.Dy()+cell-1)/cell+2
	mask = make([]bool, cw*ch)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if img.RGBAAt(x, y).A > 0 {
				cx, cy := x/cell+1, y/cell+1
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						mask[(cy+dy)*cw+cx+dx] = true
					}
				}
			}
		}
	}
	return mask, cw, ch
}

// place walks an elliptical spiral out from the center and returns the first free cell origin.
func place(g *grid, mask []bool, cw, ch int) (int, int, bool) {
	cx, cy := float64(g.w-cw)/2, float64(g.h-ch)/2
	aspect := float64(g.w) / float64(g.h)
	maxR := math.Hypot(float64(g.w), float64(g.h)) / 2
	for t := 0.0; ; {
		r := 0.4 * t
		if r > maxR {
			return 0, 0, false
		}
		x := int(cx + r*aspect*math.Cos(t)/math.Sqrt(aspect))
		y := int(cy + r*math.Sin(t)/math.Sqrt(aspect))
		if x >= 0 && y >= 0 && x+cw <= g.w && y+ch <= g.h && fits(g, mask, cw, ch, x, y) {
			return x, y, true
		}
		t += math.Min(0.3, 1/math.Max(r, 1))
	}
}

func fits(g *grid, mask []bool, cw, ch, x, y int) bool {
	if g.boxEmpty(x, y, cw, ch) {
		return true
	}
	for j := 0; j < ch; j++ {
		for i := 0; i < cw; i++ {
			if mask[j*cw+i] && g.occ[(y+j)*g.w+x+i] {
				return false
			}
		}
	}
	return true
}

// render lays out words (sorted by count, descending) with font size proportional to count.
func render(words []string, counts map[string]int, fontPath string, vertical float64) (image.Image, error) {
	data := gobold.TTF
	if fontPath != "" {
		var err error
		if data, err = os.ReadFile(fontPath); err != nil {
			return nil, err
		}
	}
	f, err := truetype.Parse(data)
	if err != nil {
		return nil, err
	}
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	g := newGrid(width/cell, height/cell)
	rng := rand.New(rand.NewSource(2026))
	top := float64(counts[words[0]])
	var skipped []string

	for i, w := range words {
		quarter := 0
		if i > 0 && rng.Float64() < vertical {
			quarter = 1 + 2*rng.Intn(2)
		}
		size := math.Max(minFont, maxFont*float64(counts[w])/top)
		img := glyph(f, w, size, quarter, palette[rng.Intn(len(palette))])
		mask, cw, ch := cellMask(img)
		x, y, ok := place(g, mask, cw, ch)
		if !ok { // never shrink to fit: size stays proportional to count
			skipped = append(skipped, w)
			continue
		}
		for j := 0; j < ch; j++ {
			for k := 0; k < cw; k++ {
				if mask[j*cw+k] {
					g.occ[(y+j)*g.w+x+k] = true
				}
			}
		}
		g.rebuild()
		pt := image.Pt((x+1)*cell, (y+1)*cell)
		draw.Draw(canvas, img.Bounds().Add(pt), img, image.Point{}, draw.Over)
	}
	if len(skipped) > 0 {
		fmt.Printf("no room for %d words, first: %v\n", len(skipped), skipped[:min(5, len(skipped))])
	}
	return canvas, nil
}
