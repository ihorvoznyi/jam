package main

import "math"

type box struct{ x, y, w, h int }

type layout struct {
	kind                        string // wings, full, narrow, strip or line
	cover, text, progress, bars box    // in wings, bars is the right wing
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
		return layout{"wings", box{x, y, cw, ch}, box{4, y + ch + 2, w - 8, 3}, box{x, y + ch + 6, cw, 1}, box{x + cw + 2, y, wing, ch}}
	case h >= 22 && (w >= 88 || w >= 72 && h < 26):
		bw, cw, bars := min(80, w-8), square(12), min(8, h-19)
		if hidden {
			bars = min(12, h-18)
		}
		rows := 14 + bars
		if stopped || silent {
			rows = 12
		}
		x, y := (w-bw)/2, (h-rows)/2
		if !hidden {
			y = min(y, h-4-rows)
		}
		return layout{"full", box{x, y, cw, 12}, box{x + cw + 3, y + 7, bw - cw - 3, 3}, box{x + cw + 3, y + 11, bw - cw - 3, 1}, box{x, y + 14, bw, bars}}
	case w >= 32 && w <= 87 && h >= 26:
		tw := min(40, w-8)
		below := 20
		if hidden {
			below = 18
		}
		ch := min(tw/2, h-below, int(float64(tw)/ratio))
		x := (w - tw) / 2
		return layout{"narrow", box{x, 2, square(ch), ch}, box{x, ch + 3, tw, 3}, box{x, ch + 7, tw, 1}, box{x, ch + 9, tw, 7}}
	case w >= 72 && h >= 8:
		cw, y := square(6), (h-6)/2
		return layout{"strip", box{2, y, cw, 6}, box{cw + 4, y, 28, 3}, box{cw + 4, y + 5, 28, 1}, box{cw + 34, y, w - cw - 36, 6}}
	}
	return layout{kind: "line", text: box{0, (h - 1) / 2, w, 1}}
}
