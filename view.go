package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

func cut(text string, width int) string { return runewidth.Truncate(text, max(width, 0), "…") }

func clock(d time.Duration) string {
	sec := int(d.Seconds())
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec/60%60, sec%60)
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// compose draws the whole screen, except a cover that the terminal shows as an image.
func (s *screen) compose(l layout) *grid {
	g := newGrid(s.w, s.h, s.light)
	c := s.cover.colors
	stopped := s.song.title == ""
	if l.kind == "line" {
		s.drawLine(g, l.text.y)
		return g
	}

	b := l.cover
	for y := range b.h {
		for x := range b.w {
			if s.cover.img == nil {
				g.put(b.x+x, b.y+y, "⡂", style{fg: gridColor})
			} else if !s.images {
				g.put(b.x+x, b.y+y, "▀", style{fg: s.small.RGBAAt(x, y*2), bg: s.small.RGBAAt(x, y*2+1)})
			}
		}
	}

	t := l.text
	bold := style{fg: c[title], bold: true}
	if stopped {
		if l.kind == "full" {
			t.y += 3
		}
		hint := "Start a song to see it here"
		if s.song.err != nil {
			hint = s.song.err.Error()
		}
		g.put(t.x, t.y, cut("Nothing is playing", t.w), bold)
		g.put(t.x, t.y+1, cut(hint, t.w), style{fg: c[muted]})
	} else if l.kind == "wings" {
		center := func(y int, text string, st style) {
			text = cut(text, t.w)
			g.put((s.w-runewidth.StringWidth(text))/2, y, text, st)
		}
		center(t.y, s.song.title, bold)
		second := s.song.artist
		if s.song.album != "" {
			second += ", " + s.song.album
		}
		center(t.y+1, second, style{fg: c[muted]})
		if !s.song.playing {
			center(t.y+2, "paused", style{fg: c[accent]})
		}
	} else {
		artistWidth := t.w
		if !s.song.playing {
			artistWidth -= 8
			g.put(t.x+t.w-6, t.y+1, "paused", style{fg: c[accent]})
		}
		g.put(t.x, t.y, cut(s.song.title, t.w), bold)
		g.put(t.x, t.y+1, cut(s.song.artist, artistWidth), style{fg: c[artist]})
		g.put(t.x, t.y+2, cut(s.song.album, t.w), style{fg: c[muted]})
	}

	if !stopped {
		s.drawProgress(g, l)
		if s.cavaErr == "" {
			switch {
			case l.kind == "wings":
				s.drawWings(g, l)
			case s.settings.Visualizer == "bars":
				s.drawBars(g, l.bars)
			default:
				s.drawDots(g, l.bars)
			}
		}
	}
	if l.controls.w > 0 {
		if !s.settings.HideKeys || s.help {
			s.drawControls(g, l)
		}
		s.drawNote(g, l)
	}
	return g
}

func (s *screen) times() (elapsed time.Duration, now, total string) {
	elapsed = s.song.position
	if s.song.playing {
		elapsed += time.Since(s.song.readAt)
	}
	if s.song.length == 0 {
		return elapsed, clock(elapsed), "--:--"
	}
	elapsed = min(elapsed, s.song.length)
	return elapsed, clock(elapsed), clock(s.song.length)
}

func (s *screen) drawProgress(g *grid, l layout) {
	c := s.cover.colors
	elapsed, now, total := s.times()
	slot := max(4, len(total))
	gap := 1
	b := l.progress
	if l.kind == "full" || l.kind == "wings" {
		gap = 2
	}
	if l.kind == "wings" { // the times are outside the bar
		b.x -= slot + gap
		b.w += 2 * (slot + gap)
	}
	width := b.w - 2*(slot+gap)
	played := 0
	if s.song.length > 0 {
		played = int(math.Round(float64(elapsed) / float64(s.song.length) * float64(width)))
	}
	playedColor := c[accent]
	if !s.song.playing {
		playedColor = c[muted]
	}
	g.put(b.x, b.y, fmt.Sprintf("%*s", slot, now), style{fg: c[title]})
	x := g.put(b.x+slot+gap, b.y, strings.Repeat("━", played), style{fg: playedColor})
	x = g.put(x, b.y, strings.Repeat("━", width-played), style{fg: c[track]})
	g.put(x+gap, b.y, total, style{fg: c[muted]})
}

func (s *screen) drawLine(g *grid, y int) {
	c := s.cover.colors
	bold := style{fg: c[title], bold: true}
	if s.song.title == "" {
		g.put(0, y, cut("Nothing is playing", s.w), bold)
		return
	}
	symbol := "▶ "
	if !s.song.playing {
		symbol = "⏸ "
	}
	_, now, total := s.times()
	timesAt := s.w - len(now+" / "+total)
	x := g.put(0, y, symbol, style{fg: c[accent]})
	room := timesAt - 3 - x
	x = g.put(x, y, cut(s.song.title, room), bold)
	if by := " · " + s.song.artist; runewidth.StringWidth(s.song.title+by) <= room {
		g.put(x, y, by, style{fg: c[artist]})
	}
	x = g.put(max(timesAt, 2), y, now, style{fg: c[title]})
	g.put(x, y, " / "+total, style{fg: c[muted]})
}

func (s *screen) drawControls(g *grid, l layout) {
	c := s.cover.colors
	space := [2]string{"space", "pause"}
	if !s.song.playing {
		space[1] = "play " // as wide as "pause", so that nothing moves
	}
	view, help, quit := [2]string{"v", "view"}, [2]string{"?", "keys"}, [2]string{"q", "quit"}
	hide := [2]string{"c", "hide"}
	if s.settings.HideKeys {
		hide[1] = "show"
	}
	look := [2]string{"s", "style"}
	items, gap := [][2]string{space, view, look, help}, 4
	switch stopped := s.song.title == ""; {
	case s.help && stopped:
		items, gap = [][2]string{{"←/→", "song"}, {"a/d", "seek"}, {"+/−", "volume"}, hide, quit}, 2
	case s.help:
		items, gap = [][2]string{space, {"←/→", "song"}, {"a/d", "seek"}, {"+/−", "volume"}, view, look, hide, quit}, 2
	case stopped:
		items = [][2]string{help, quit}
	case l.kind == "narrow":
		items = [][2]string{view, help}
	}
	if l.kind == "wings" { // Wings has one style
		items = slices.DeleteFunc(items, func(item [2]string) bool { return item == look })
	}

	b := l.controls
	volume := "volume " + s.song.volume
	length := func(gap int) int {
		n := -gap
		for _, item := range items {
			n += runewidth.StringWidth(item[0]+" "+item[1]) + gap
		}
		return n
	}
	if s.help && length(gap)+gap+len(volume) > b.w {
		gap = 1
	}

	lines := [][][2]string{nil}
	x := 0
	for _, item := range items {
		n := runewidth.StringWidth(item[0] + " " + item[1])
		if x > 0 && x+n > b.w {
			lines = append(lines, nil)
			x = 0
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], item)
		x += n + gap
	}
	y := max(b.y+1-len(lines), s.h-4) // the last line is on the controls row, if there is room above it
	for i, line := range lines {
		x := b.x
		for _, item := range line {
			x = g.put(x, y+i, item[0]+" ", style{fg: c[accent]})
			x = g.put(x, y+i, item[1], style{fg: c[muted]}) + gap
		}
	}
	if s.song.volume != "" && len(lines) == 1 && length(gap)+min(gap, 2)+len(volume) <= b.w {
		x := g.put(b.x+b.w-len(volume), b.y, "volume ", style{fg: c[muted]})
		g.put(x, b.y, s.song.volume, style{fg: c[title]})
	}
}

// drawNote shows a problem under the controls, also when they are hidden.
func (s *screen) drawNote(g *grid, l layout) {
	note := s.cavaErr
	if s.settings.View == "wings" && l.kind != "wings" && s.song.title != "" {
		note = "Wings needs a pane of 80 × 22"
	}
	if !s.help {
		g.put(l.controls.x, s.h-1, cut(note, l.controls.w), style{fg: s.cover.colors[muted]})
	}
}
