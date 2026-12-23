package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const clearScreen = "\x1b_Ga=d,d=A,q=2\x1b\\\x1b[0m\x1b[2J"

var keys = map[string]string{
	" ": "toggle", "p": "toggle",
	"\x1b[C": "next", "l": "next", "\x1b[D": "prev", "h": "prev",
	"d": "forward", "a": "back",
	"+": "louder", "=": "louder", "-": "quieter",
}

// The same keys on a Ukrainian keyboard.
var latin = strings.NewReplacer("й", "q", "м", "v", "і", "s", "с", "c", "ф", "a", "в", "d", "з", "p", "р", "h", "д", "l")

type settings struct {
	View       string `json:"view"`       // compact or wings
	Visualizer string `json:"visualizer"` // dots or bars
	HideKeys   bool   `json:"hide_keys"`
}

type screen struct {
	w, h     int
	ratio    float64
	images   bool
	help     bool
	settings settings

	ready   bool // the first song, or no song, is known
	song    song
	cover   cover
	pending *song // waits for its cover, so that everything changes together

	levels, lastSound [levelCount]float64
	heardAt           time.Time
	cavaErr           string

	last  *grid
	shown shown
	small *image.RGBA
	light []color.RGBA
}

// shown is what the cover area has now. The cover is drawn again only when this changes.
type shown struct {
	w, h int
	url  string
	box  box
}

var version = "dev" // set by the release build

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("jam", version)
		return
	}
	stdin := int(os.Stdin.Fd())
	old, err := term.MakeRaw(stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "jam needs a terminal")
		os.Exit(1)
	}
	defer term.Restore(stdin, old)
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print(clearScreen + "\x1b[?25h\x1b[?1049l")

	s := screen{images: supportsImages(), cover: cover{colors: defaultColors}, settings: settings{View: "compact", Visualizer: "dots"}}
	dir, _ := os.UserConfigDir()
	settingsFile := filepath.Join(dir, "jam", "settings.json")
	saved, _ := os.ReadFile(settingsFile)
	json.Unmarshal(saved, &s.settings)
	save := func() {
		data, _ := json.MarshalIndent(s.settings, "", "  ")
		os.MkdirAll(filepath.Dir(settingsFile), 0o755)
		os.WriteFile(settingsFile, data, 0o644)
	}
	save()

	input := make(chan string)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				input <- "q"
				return
			}
			for in := latin.Replace(string(buf[:n])); in != ""; {
				_, size := utf8.DecodeRuneInString(in)
				if strings.HasPrefix(in, "\x1b[") {
					size = min(3, len(in))
				}
				input <- in[:size]
				in = in[size:]
			}
		}
	}()
	cmds, songs := make(chan string, 4), make(chan song)
	go runSpotify(cmds, songs)
	covers, frames := make(chan cover), make(chan frame)
	ctx, stopCava := context.WithCancel(context.Background())
	cavaDone := make(chan struct{})
	go func() {
		runCava(ctx, frames)
		close(cavaDone)
	}()
	defer func() {
		stopCava()
		<-cavaDone
	}()
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGHUP)

	s.measure()
	for {
		select {
		case k := <-input:
			switch k {
			case "q", "\x1b", "\x03":
				return
			case "v":
				if s.settings.View == "wings" {
					s.settings.View = "compact"
				} else {
					s.settings.View = "wings"
				}
				save()
			case "s":
				if s.settings.Visualizer == "bars" {
					s.settings.Visualizer = "dots"
				} else {
					s.settings.Visualizer = "bars"
				}
				save()
			case "c":
				s.settings.HideKeys = !s.settings.HideKeys
				save()
			case "?":
				s.help = !s.help
			}
			if c, ok := keys[k]; ok {
				select {
				case cmds <- c:
				default:
				}
			}
		case <-quit:
			return
		case <-resized:
			s.measure()
		case n := <-songs:
			if n.title != "" && n.coverURL != s.cover.url {
				if s.pending == nil || s.pending.coverURL != n.coverURL {
					go fetchCover(n.coverURL, covers)
				}
				s.pending = &n
				continue
			}
			s.show(n)
		case c := <-covers:
			if s.pending == nil || s.pending.coverURL != c.url {
				continue
			}
			s.cover = c
			s.show(*s.pending)
		case f := <-frames:
			s.cavaErr = f.err
			if f.err == "" {
				s.hear(f.bars)
				if !s.song.playing {
					continue
				}
			}
		}
		if s.ready {
			s.draw()
		}
	}
}

func (s *screen) show(n song) {
	changed := n.title != s.song.title || n.artist != s.song.artist || n.album != s.song.album
	if n.title == "" {
		s.cover = cover{colors: defaultColors}
	}
	if !n.playing {
		if changed {
			s.lastSound = [levelCount]float64{}
		}
		s.levels = s.lastSound // the bars fell while the pause was not known yet
	}
	s.song, s.pending, s.ready = n, nil, true
}

func (s *screen) measure() {
	s.w, s.h, s.ratio = 80, 24, 2
	if size, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ); err == nil && size.Col > 0 && size.Row > 0 {
		s.w, s.h = int(size.Col), int(size.Row)
		if size.Xpixel > 0 && size.Ypixel > 0 {
			s.ratio = float64(size.Ypixel) / float64(s.h) / (float64(size.Xpixel) / float64(s.w))
		}
	}
}

func (s *screen) draw() {
	l := place(s.w, s.h, s.ratio, s.settings.View == "wings", s.song.title == "", s.cavaErr != "", s.settings.HideKeys && !s.help)
	before, after := "", ""
	if now := (shown{s.w, s.h, s.cover.url, l.cover}); s.last == nil || now != s.shown {
		s.shown, s.last = now, newGrid(s.w, s.h, nil)
		before = clearScreen
		s.light = nil
		// With 256 colors the light would show as bands.
		if s.cover.img != nil && l.cover.w > 0 && l.kind != "wings" && fullColor {
			s.light = coverLight(s.w, s.h, l.cover, s.cover.tint)
		}
		if s.cover.img != nil && l.cover.w > 0 {
			if s.images {
				after = placeImage(s.cover.png, l.cover)
			} else {
				s.small = shrink(s.cover.img, l.cover.w, l.cover.h*2)
			}
		}
	}
	g := s.compose(l)
	if out := before + g.changes(s.last) + after; out != "" {
		fmt.Print("\x1b[?2026h" + out + "\x1b[?2026l")
	}
	s.last = g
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
