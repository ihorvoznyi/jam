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
	g := newGrid(s.w, s.h)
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
	if l.kind != "strip" || s.h >= 14 { // a shorter strip has no room for it
		if !s.settings.HideKeys || s.help {
			s.drawFooter(g, l.kind)
		}
		s.drawNote(g, l.kind)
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

func (s *screen) drawFooter(g *grid, kind string) {
	narrow := kind == "narrow"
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
	case narrow:
		items = [][2]string{view, help}
	}
	if kind == "wings" { // Wings has one style
		items = slices.DeleteFunc(items, func(item [2]string) bool { return item == look })
	}

	x, y, right := 4, s.h-3, s.w-4
	for _, item := range items {
		if x > 4 && x+runewidth.StringWidth(item[0]+" "+item[1]) > right {
			x, y = 4, y+1
		}
		x = g.put(x, y, item[0]+" ", style{fg: c[accent]})
		x = g.put(x, y, item[1], style{fg: c[muted]}) + gap
	}
	volumeAt := right - len("volume "+s.song.volume)
	if s.song.volume != "" && !(narrow && s.help) && volumeAt >= x-gap+2 {
		g.put(volumeAt, y, "volume ", style{fg: c[muted]})
		g.put(volumeAt+7, y, s.song.volume, style{fg: c[title]})
	}
}

// drawNote shows a problem under the footer, also when the footer is hidden.
func (s *screen) drawNote(g *grid, kind string) {
	note := s.cavaErr
	if s.settings.View == "wings" && kind != "wings" && s.song.title != "" {
		note = "Wings needs a pane of 80 × 22"
	}
	if !s.help {
		g.put(4, s.h-2, cut(note, s.w-8), style{fg: s.cover.colors[muted]})
	}
}
