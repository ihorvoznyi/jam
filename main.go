package main

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

const clearScreen = "\x1b_Ga=d,d=A,q=2\x1b\\\x1b[0m\x1b[2J"

var keys = map[string]string{
	" ": "toggle", "p": "toggle",
	"\x1b[C": "next", "l": "next", "\x1b[D": "prev", "h": "prev",
	"d": "forward", "a": "back",
	"+": "louder", "=": "louder", "-": "quieter",
}

type screen struct {
	w, h     int
	images   bool
	song     song
	cover    cover
	bars     []byte
	cavaErr  string
	coverRow int
}

func main() {
	stdin := int(os.Stdin.Fd())
	old, err := term.MakeRaw(stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "jam needs a terminal")
		os.Exit(1)
	}
	defer term.Restore(stdin, old)
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print(clearScreen + "\x1b[?25h\x1b[?1049l")

	s := screen{images: supportsImages(), cover: cover{accent: grey}}
	input := make(chan string)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				input <- "q"
				return
			}
			input <- string(buf[:n])
		}
	}()
	cmds, songs := make(chan string, 4), make(chan song)
	go runSpotify(cmds, songs)
	covers, frames := make(chan cover), make(chan frame)
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGHUP)

	stopCava := s.resize(frames)
	for {
		select {
		case k := <-input:
			if k == "q" || k == "\x1b" || k == "\x03" {
				stopCava()
				return
			}
			if c, ok := keys[k]; ok {
				select {
				case cmds <- c:
				default:
				}
			}
		case <-quit:
			stopCava()
			return
		case <-resized:
			stopCava()
			stopCava = s.resize(frames)
		case n := <-songs:
			if n.coverURL != s.song.coverURL {
				go fetchCover(n.coverURL, covers)
			}
			if n.title == "" != (s.song.title == "") {
				fmt.Print(clearScreen)
			}
			s.song = n
			if n.title == "" {
				s.cover = cover{accent: grey}
			}
		case c := <-covers:
			if c.url == s.song.coverURL {
				s.cover = c
				if c.img == nil {
					fmt.Print(clearScreen)
				}
				s.drawCover()
			}
		case f := <-frames:
			s.bars, s.cavaErr = f.bars, f.err
		}
		s.draw()
	}
}

// supportsImages asks the terminal; the trailing "\x1b[c" is always answered, so the read never hangs.
func supportsImages() bool {
	fmt.Print("\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\\x1b[c")
	var reply strings.Builder
	buf := make([]byte, 64)
	for !strings.Contains(reply.String(), "\x1b[?") || !strings.HasSuffix(reply.String(), "c") {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return false
		}
		reply.Write(buf[:n])
	}
	return strings.Contains(reply.String(), "i=31;OK")
}

func (s *screen) resize(frames chan<- frame) context.CancelFunc {
	s.w, s.h, _ = term.GetSize(int(os.Stdout.Fd()))
	s.coverRow = max(min((s.h-4)/2, (s.w-28)/2, 20), 0)
	s.bars = nil
	fmt.Print(clearScreen)
	s.drawCover()
	ctx, cancel := context.WithCancel(context.Background())
	go runCava(ctx, max((s.w-4)/2, 1), frames)
	return cancel
}

func (s *screen) drawCover() {
	if s.cover.img == nil || s.coverRow < 4 {
		return
	}
	if s.images {
		fmt.Print(drawImage(s.cover.img, 2, 3, s.coverRow))
	} else {
		fmt.Print(drawBlocks(s.cover.img, 2, 3, s.coverRow))
	}
}

func clock(d time.Duration) string {
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func (s *screen) draw() {
	var out strings.Builder
	out.WriteString("\x1b[?2026h")
	line := func(row, col int, style, text string) {
		text = runewidth.Truncate(text, max(s.w-col-1, 0), "…")
		fmt.Fprintf(&out, "\x1b[%d;%dH%s%s\x1b[0m\x1b[K", row, col, style, text)
	}
	n := s.song
	accent := fg(s.cover.accent)
	if n.title == "" {
		msg := "Play something in Spotify"
		if n.err != nil {
			msg = n.err.Error()
		}
		line(2, 3, "", msg)
	} else {
		left, top := 3, 2
		if s.coverRow >= 4 {
			left, top = s.coverRow*2+6, 2+(s.coverRow-5)/2
		}
		line(top, left, "\x1b[1m"+accent, n.title)
		line(top+1, left, "", n.artist)
		line(top+2, left, "\x1b[2m", n.album)
		pos := n.position
		if n.playing {
			pos = min(pos+time.Since(n.readAt), n.length)
		}
		times := clock(pos) + " / " + clock(n.length)
		width := max(min(s.w-left-len(times)-3, 40), 1)
		done := int(int64(width) * int64(pos) / int64(max(n.length, 1)))
		fmt.Fprintf(&out, "\x1b[%d;%dH%s%s\x1b[0;2m%s\x1b[0m %s\x1b[K", top+4, left,
			accent, strings.Repeat("━", done), strings.Repeat("─", max(width-done, 0)), times)
	}

	first := max(s.coverRow+3, 8)
	if s.cavaErr != "" {
		line(first, 3, "", s.cavaErr)
	} else {
		s.drawBars(&out, first, s.h-2)
	}
	line(s.h, 3, "\x1b[2m", "space pause  ←/→ song  a/d seek  +/- volume "+n.volume+"  q quit")
	out.WriteString("\x1b[?2026l")
	fmt.Print(out.String())
}

func (s *screen) drawBars(out *strings.Builder, first, last int) {
	levels := []rune(" ▁▂▃▄▅▆▇█")
	rows := last - first + 1
	a := s.cover.accent
	for r := range max(rows, 0) {
		fade := 0.45 + 0.55*float64(rows-r)/float64(rows)
		c := color.RGBA{uint8(float64(a.R) * fade), uint8(float64(a.G) * fade), uint8(float64(a.B) * fade), 255}
		fmt.Fprintf(out, "\x1b[%d;3H%s", first+r, fg(c))
		for _, b := range s.bars {
			height := int(b)*rows*8/255 - (rows-1-r)*8
			out.WriteRune(levels[max(min(height, 8), 0)])
			out.WriteByte(' ')
		}
		out.WriteString("\x1b[0m\x1b[K")
	}
}
