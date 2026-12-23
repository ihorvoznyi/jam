package main

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type song struct {
	playing              bool
	title, artist, album string
	length, position     time.Duration
	volume               string
	coverURL             string
	readAt               time.Time
	err                  error
}

const statusScript = `
if application "Spotify" is not running then return ""
tell application "Spotify"
	if player state is stopped then return ""
	set t to current track
	set cover to ""
	try
		set cover to (artwork url of t) as text
	end try
	set AppleScript's text item delimiters to linefeed
	set info to {player state as text, name of t, artist of t, album of t, duration of t, round (player position * 1000), sound volume, cover}
	return info as text
end tell`

// Spotify stores a volume 1 lower than it is given, so 11 and 9 move it by 10. It ignores negative positions.
var commands = map[string]string{
	"toggle":  "playpause",
	"next":    "next track",
	"prev":    "previous track",
	"forward": "set player position to (player position + 5)",
	"back":    "set player position to ((player position - 5) * ((player position > 5) as integer))",
	"louder":  "set sound volume to (sound volume + 11)",
	"quieter": "set sound volume to (sound volume - 9)",
}

func osascript(script string) (string, error) {
	out, err := exec.Command("osascript", "-e", script).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		err = errors.New(strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSuffix(string(out), "\n"), err
}

func currentSong() song {
	out, err := osascript(statusScript)
	f := strings.Split(out, "\n")
	if err != nil || len(f) < 8 {
		return song{err: err}
	}
	ms := func(s string) time.Duration {
		n, _ := strconv.Atoi(s)
		return time.Duration(n) * time.Millisecond
	}
	return song{
		playing: f[0] == "playing", title: f[1], artist: f[2], album: f[3],
		length: ms(f[4]), position: ms(f[5]), volume: f[6], coverURL: f[7],
		readAt: time.Now(),
	}
}

func runSpotify(cmds <-chan string, songs chan<- song) {
	for {
		songs <- currentSong()
		select {
		case c := <-cmds:
			osascript(`tell application "Spotify" to ` + commands[c])
		case <-time.After(time.Second):
		}
	}
}
