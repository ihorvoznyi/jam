package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"strings"
)

type cover struct {
	url    string
	img    image.Image
	accent color.RGBA
}

var grey = color.RGBA{200, 200, 200, 255}

func fetchCover(url string, covers chan<- cover) {
	c := cover{url: url, accent: grey}
	if resp, err := http.Get(url); err == nil {
		defer resp.Body.Close()
		if img, _, err := image.Decode(resp.Body); err == nil {
			c.img, c.accent = img, accentOf(img)
		}
	}
	covers <- c
}

// shrink averages the image down to w by h pixels.
func shrink(img image.Image, w, h int) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			var r, g, bl, n uint32
			for sy := y * b.Dy() / h; sy < (y+1)*b.Dy()/h; sy++ {
				for sx := x * b.Dx() / w; sx < (x+1)*b.Dx()/w; sx++ {
					pr, pg, pb, _ := img.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
					r, g, bl, n = r+pr>>8, g+pg>>8, bl+pb>>8, n+1
				}
			}
			n = max(n, 1)
			out.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 255})
		}
	}
	return out
}

// accentOf averages the cover weighted towards vivid pixels, then brightens it for dark terminals.
func accentOf(img image.Image) color.RGBA {
	small := shrink(img, 32, 32)
	var r, g, b, total float64
	for i := 0; i < len(small.Pix); i += 4 {
		pr, pg, pb := float64(small.Pix[i]), float64(small.Pix[i+1]), float64(small.Pix[i+2])
		vivid := max(pr, pg, pb) - min(pr, pg, pb)
		w := vivid*vivid + 1
		r, g, b, total = r+pr*w, g+pg*w, b+pb*w, total+w
	}
	scale := 230 / max(r/total, g/total, b/total, 1)
	return color.RGBA{uint8(r / total * scale), uint8(g / total * scale), uint8(b / total * scale), 255}
}

func fg(c color.RGBA) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B) }

func drawBlocks(img image.Image, top, left, rows int) string {
	small := shrink(img, rows*2, rows*2)
	var s strings.Builder
	for y := range rows {
		fmt.Fprintf(&s, "\x1b[%d;%dH", top+y, left)
		for x := range rows * 2 {
			lower := small.RGBAAt(x, y*2+1)
			fmt.Fprintf(&s, "%s\x1b[48;2;%d;%d;%dm▀", fg(small.RGBAAt(x, y*2)), lower.R, lower.G, lower.B)
		}
		s.WriteString("\x1b[0m")
	}
	return s.String()
}

// drawImage uses the Kitty graphics protocol: https://sw.kovidgoyal.net/kitty/graphics-protocol/
func drawImage(img image.Image, top, left, rows int) string {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	data := base64.StdEncoding.EncodeToString(buf.Bytes())
	var s strings.Builder
	fmt.Fprintf(&s, "\x1b[%d;%dH", top, left)
	keys := fmt.Sprintf("a=T,f=100,i=1,q=2,C=1,c=%d,r=%d,", rows*2, rows)
	for len(data) > 0 {
		n := min(4096, len(data))
		more := 0
		if n < len(data) {
			more = 1
		}
		fmt.Fprintf(&s, "\x1b_G%sm=%d;%s\x1b\\", keys, more, data[:n])
		data, keys = data[n:], ""
	}
	return s.String()
}
