package main

import "math"

type box struct{ x, y, w, h int }

type layout struct {
	kind                        string // wings, full, narrow, strip or line
	cover, text, progress, bars box    // in wings, bars is the right wing
	controls                    box    // empty if there is no room
}

// place picks the layout and positions everything. ratio is the height of a terminal cell divided by its width.
// hidden means that the controls are hidden, so their rows are free.
func place(w, h int, ratio float64, wings, stopped, silent, hidden bool) layout {
	square := func(rows int) int { return int(math.Round(float64(rows) * ratio)) }
	switch {
	case wings && !stopped && w >= 80 && h >= 22:
		ch := min(20, h-12)
		y := (h - ch - 10) / 2
		if hidden {
			ch = min(20, h-11)
			y = (h - ch - 7) / 2
		}
		cw := square(ch)
		x, wing := (w-cw)/2, (w-cw-12)/2
		return layout{"wings", box{x, y, cw, ch}, box{4, y + ch + 2, w - 8, 3}, box{x, y + ch + 6, cw, 1}, box{x + cw + 2, y, wing, ch},
			box{x - 2 - wing, h - 2, cw + 4 + 2*wing, 1}}
	case w >= 88 && h >= 24:
		cw, gap, bars := square(12), 2, 8
		y := (h - 22) / 2
		if h < 30 {
			gap, bars = 1, 6
			y = (h - 21) / 2
		}
		if hidden {
			gap, bars = 2, min(12, h-18)
			y = (h - 14 - bars) / 2
		}
		if stopped || silent {
			y = (h - 12) / 2
		}
		x := (w - 80) / 2
		return layout{"full", box{x, y, cw, 12}, box{x + cw + 3, y + 7, 77 - cw, 3}, box{x + cw + 3, y + 11, 77 - cw, 1}, box{x, y + 12 + gap, 80, bars},
			box{x, h - 2, 80, 1}}
	case w >= 32 && w <= 87 && h >= 26:
		tw := min(40, w-8)
		below := 20
		if hidden {
			below = 18
		}
		ch := min(tw/2, h-below, int(float64(tw)/ratio))
		x := (w - tw) / 2
		return layout{"narrow", box{x, 2, square(ch), ch}, box{x, ch + 3, tw, 3}, box{x, ch + 7, tw, 1}, box{x, ch + 9, tw, 7},
			box{x, h - 2, tw, 1}}
	case w >= 72 && h >= 8:
		cw, y := square(6), (h-6)/2
		l := layout{"strip", box{2, y, cw, 6}, box{cw + 4, y, 28, 3}, box{cw + 4, y + 5, 28, 1}, box{cw + 34, y, w - cw - 36, 6}, box{}}
		if h >= 14 {
			l.controls = box{2, h - 2, w - 4, 1}
		}
		return l
	}
	return layout{kind: "line", text: box{0, (h - 1) / 2, w, 1}}
}
