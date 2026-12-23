package main

import (
	"image"
	"image/color"
	"math"
)

type palette [7]color.RGBA

const (
	title = iota
	artist
	muted
	accent
	track
	ramp0
	ramp1
)

var (
	defaultColors = palette{hex(0xf2e5b2), hex(0xd9c4a4), hex(0xa89078), hex(0xd6a455), hex(0x4a2f1d), hex(0x6c2f17), hex(0xb96a30)}
	gridColor     = hex(0x6c4a30)

	// Lightness and chroma in OKLCH for each role. The hue comes from the cover.
	roles = [7][2]float64{{0.92, 0.07}, {0.83, 0.05}, {0.69, 0.045}, {0.75, 0.12}, {0.33, 0.05}, {0.46, 0.10}, {0.60, 0.12}}
)

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

// ramp goes from low (0) to high (1).
func (p palette) ramp(at float64) color.RGBA {
	stops := [4]color.RGBA{p[ramp0], p[ramp1], p[accent], p[title]}
	i := min(int(at*3), 2)
	t := at*3 - float64(i)
	mix := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t)) }
	a, b := stops[i], stops[i+1]
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

type lch struct{ l, c, h float64 }

// meanHue is the circular mean weighted by chroma.
func meanHue(pixels []lch) float64 {
	var x, y float64
	for _, p := range pixels {
		x += p.c * math.Cos(p.h)
		y += p.c * math.Sin(p.h)
	}
	return math.Atan2(y, x)
}

// colorsFrom also returns the main hue and chroma 1, or chroma 0 for a black and white cover.
func colorsFrom(img image.Image) (palette, lch) {
	small := shrink(img, 48, 48)
	const few = 46 // 2% of the pixels
	var vivid []lch
	var groups [24][]lch
	var weight [24]float64
	for i := 0; i < len(small.Pix); i += 4 {
		p := toLCH(small.Pix[i], small.Pix[i+1], small.Pix[i+2])
		if p.l < 0.25 || p.l > 0.95 || p.c < 0.04 {
			continue
		}
		vivid = append(vivid, p)
		g := int((p.h+math.Pi)/(2*math.Pi)*24) % 24
		groups[g] = append(groups[g], p)
		weight[g] += p.c
	}
	var out palette
	if len(vivid) < few { // a black and white cover gets greys
		for i, role := range roles {
			out[i] = fromLCH(lch{l: role[0]})
		}
		return out, lch{}
	}
	top := 0
	for g := range weight {
		if weight[g] > weight[top] {
			top = g
		}
	}
	mainHue := meanHue(groups[top])

	for i, role := range roles {
		var near []lch
		for _, p := range vivid {
			if math.Abs(p.l-role[0]) <= 0.08 {
				near = append(near, p)
			}
		}
		turn := 0.0
		if len(near) >= few {
			turn = math.Remainder(meanHue(near)-mainHue, 2*math.Pi)
			turn = max(-math.Pi/4, min(math.Pi/4, turn))
		}
		out[i] = fromLCH(lch{role[0], role[1], mainHue + turn})
	}
	return out, lch{c: 1, h: mainHue}
}

// coverLight is the background of each cell: light at the cover, dark far from it.
func coverLight(w, h int, cover box, tint lch) []color.RGBA {
	out := make([]color.RGBA, w*h)
	cx, cy := float64(cover.x)+float64(cover.w)/2, float64(cover.y)+float64(cover.h)/2
	for i := range out {
		d := math.Hypot((float64(i%w)-cx)/(0.65*float64(w)), (float64(i/w)-cy)/(0.96*float64(h)))
		g := math.Pow(max(0, 1-d), 1.4)
		out[i] = fromLCH(lch{0.15 + 0.17*g, (0.02 + 0.07*g) * tint.c, tint.h})
	}
	return out
}

// Conversions from https://bottosson.github.io/posts/oklab/
func toLCH(r8, g8, b8 uint8) lch {
	linear := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r, g, b := linear(r8), linear(g8), linear(b8)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s
	return lch{0.2104542553*l + 0.7936177850*m - 0.0040720468*s, math.Hypot(A, B), math.Atan2(B, A)}
}

// fromLCH lowers the chroma until the color fits in sRGB.
func fromLCH(p lch) color.RGBA {
	for ; ; p.c -= 0.002 {
		A, B := p.c*math.Cos(p.h), p.c*math.Sin(p.h)
		l := math.Pow(p.l+0.3963377774*A+0.2158037573*B, 3)
		m := math.Pow(p.l-0.1055613458*A-0.0638541728*B, 3)
		s := math.Pow(p.l-0.0894841775*A-1.2914855480*B, 3)
		rgb := [3]float64{
			4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
			-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
			-0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
		}
		if p.c > 0 && (min(rgb[0], rgb[1], rgb[2]) < 0 || max(rgb[0], rgb[1], rgb[2]) > 1) {
			continue
		}
		encode := func(c float64) uint8 {
			if c <= 0.0031308 {
				return uint8(math.Round(c * 12.92 * 255))
			}
			return uint8(math.Round((1.055*math.Pow(c, 1/2.4) - 0.055) * 255))
		}
		return color.RGBA{encode(rgb[0]), encode(rgb[1]), encode(rgb[2]), 255}
	}
}

// nearest256 finds the closest color in the 6x6x6 cube and the greys of a 256-color terminal.
func nearest256(c color.RGBA) int {
	best, bestDistance := 0, math.MaxInt
	for i := 16; i < 256; i++ {
		var r, g, b int
		if i >= 232 {
			r = 8 + (i-232)*10
			g, b = r, r
		} else {
			level := func(n int) int { return min(n, 1)*55 + n*40 }
			r, g, b = level((i-16)/36), level((i-16)/6%6), level((i-16)%6)
		}
		dr, dg, db := r-int(c.R), g-int(c.G), b-int(c.B)
		if d := dr*dr + dg*dg + db*db; d < bestDistance {
			best, bestDistance = i, d
		}
	}
	return best
}
