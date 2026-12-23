package main

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
)

var fullColor = os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit"

type style struct {
	fg, bg color.RGBA
	bold   bool
}

// cell holds one character. The second half of a wide character has empty text.
type cell struct {
	text string
	style
}

type grid struct {
	w, h  int
	cells []cell
	light []color.RGBA // the background of each cell, or nil for the background of the terminal
}

func newGrid(w, h int, light []color.RGBA) *grid {
	g := &grid{w, h, make([]cell, w*h), light}
	for i := range g.cells {
		g.cells[i].text = " "
		if light != nil {
			g.cells[i].bg = light[i]
		}
	}
	return g
}

// put writes text and returns the column after it.
func (g *grid) put(x, y int, text string, s style) int {
	if y < 0 || y >= g.h {
		return x
	}
	for _, r := range text {
		width := runewidth.RuneWidth(r)
		switch {
		case unicode.IsControl(r):
		case x < 0 || x+width > g.w:
			return x
		case width == 0 && x > 0:
			g.cells[y*g.w+x-1].text += string(r)
		case width > 0:
			s := s
			if s.bg.A == 0 && g.light != nil {
				s.bg = g.light[y*g.w+x]
			}
			g.cells[y*g.w+x] = cell{string(r), s}
			if width == 2 {
				g.cells[y*g.w+x+1] = cell{"", s}
			}
			x += width
		}
	}
	return x
}

func (s style) escape() string {
	out := "\x1b[0"
	if s.bold {
		out += ";1"
	}
	for i, c := range [2]color.RGBA{s.fg, s.bg} {
		if c.A == 0 {
			continue
		}
		if fullColor {
			out += fmt.Sprintf(";%d;2;%d;%d;%d", 38+i*10, c.R, c.G, c.B)
		} else {
			out += fmt.Sprintf(";%d;5;%d", 38+i*10, nearest256(c))
		}
	}
	return out + "m"
}

// changes returns the output that turns the old screen into this one.
func (g *grid) changes(old *grid) string {
	var out strings.Builder
	var current style
	next := -1 // the cell where the cursor is, if known
	for i, c := range g.cells {
		if c == old.cells[i] || c.text == "" {
			continue
		}
		if i != next || i%g.w == 0 {
			fmt.Fprintf(&out, "\x1b[%d;%dH", i/g.w+1, i%g.w+1)
		}
		if out.Len() == 0 || c.style != current || next == -1 {
			out.WriteString(c.style.escape())
			current = c.style
		}
		out.WriteString(c.text)
		next = i + 1
		if len([]rune(c.text)) > 1 || runewidth.StringWidth(c.text) > 1 {
			next = -2
		}
	}
	return out.String()
}
