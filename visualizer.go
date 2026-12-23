package main

import (
	"image/color"
	"math"
	"time"
)

const (
	levelCount    = 40
	fallPerSecond = 0.7
)

// hear moves the levels: they rise at once and fall slowly.
func (s *screen) hear(bars []byte) {
	seconds := min(time.Since(s.heardAt).Seconds(), 0.1)
	s.heardAt = time.Now()
	if !s.song.playing {
		return
	}
	sound := false
	for i := range s.levels {
		s.levels[i] = max(float64(bars[i])/255, s.levels[i]-fallPerSecond*seconds)
		sound = sound || bars[i] > 0
	}
	if sound {
		s.lastSound = s.levels
	}
}

// heights stretches the levels to n columns. Each column is 1 to steps high.
func (s *screen) heights(n int, limit float64, steps int) []int {
	out := make([]int, n)
	for i := range out {
		at := float64(i) * (levelCount - 1) / float64(max(n-1, 1))
		low := int(at)
		high := min(low+1, levelCount-1)
		level := s.levels[low] + (s.levels[high]-s.levels[low])*(at-float64(low))
		out[i] = max(1, int(math.Round(min(level, limit)*float64(steps))))
	}
	return out
}

func (s *screen) rampColor(at float64) color.RGBA {
	if !s.song.playing {
		at = 0
	}
	return s.cover.colors.ramp(at)
}

func (s *screen) drawDots(g *grid, b box) {
	bits := [2][4]rune{{0x40, 0x04, 0x02, 0x01}, {0x80, 0x20, 0x10, 0x08}} // bottom to top
	heights := s.heights(b.w*2, 1, b.h*4)
	for row := range b.h {
		st := style{fg: s.rampColor(float64(row) / float64(b.h-1))}
		for x := range b.w {
			r := rune(0x2800)
			for side := range 2 {
				for d := range max(0, min(4, heights[x*2+side]-row*4)) {
					r |= bits[side][d]
				}
			}
			if r != 0x2800 {
				g.put(b.x+x, b.y+b.h-1-row, string(r), st)
			}
		}
	}
}

func (s *screen) drawBars(g *grid, b box) {
	blocks := []rune("▁▂▃▄▅▆▇█")
	for i, height := range s.heights((b.w+1)/2, 1, b.h*8) {
		for row := 0; row*8 < height; row++ {
			st := style{fg: s.rampColor(float64(row) / float64(b.h-1))}
			g.put(b.x+i*2, b.y+b.h-1-row, string(blocks[min(height-row*8, 8)-1]), st)
		}
	}
}

func (s *screen) drawWings(g *grid, l layout) {
	n := l.bars.w / 2
	middle := l.bars.y + l.bars.h/2
	for i, height := range s.heights(n, 0.85, l.bars.h) {
		st := style{fg: s.rampColor(1 - float64(i)/float64(n))}
		for _, x := range [2]int{l.bars.x + i*2, l.cover.x - 3 - i*2} {
			for row := 0; row*2 < height; row++ {
				up, down := "█", "█"
				if height-row*2 == 1 {
					up, down = "▄", "▀"
				}
				g.put(x, middle-1-row, up, st)
				g.put(x, middle+row, down, st)
			}
		}
	}
}
