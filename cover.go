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
	"time"
)

type cover struct {
	url    string
	img    image.Image
	png    string // base64, for terminals that show images
	colors palette
	tint   lch
}

func fetchCover(url string, covers chan<- cover) {
	c := cover{url: url, colors: defaultColors}
	client := http.Client{Timeout: 3 * time.Second}
	if resp, err := client.Get(url); err == nil {
		defer resp.Body.Close()
		if img, _, err := image.Decode(resp.Body); err == nil {
			var buf bytes.Buffer
			png.Encode(&buf, img)
			c.img, c.png = img, base64.StdEncoding.EncodeToString(buf.Bytes())
			c.colors, c.tint = colorsFrom(img)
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

// placeImage uses the Kitty graphics protocol: https://sw.kovidgoyal.net/kitty/graphics-protocol/
func placeImage(data string, b box) string {
	var s strings.Builder
	fmt.Fprintf(&s, "\x1b[%d;%dH", b.y+1, b.x+1)
	keys := fmt.Sprintf("a=T,f=100,i=1,q=2,C=1,c=%d,r=%d,", b.w, b.h)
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
