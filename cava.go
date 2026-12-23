package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const cavaConfig = `[general]
bars = %d
framerate = 30
[input]
method = coreaudio
source = tap
[output]
method = raw
raw_target = /dev/stdout
data_format = binary
bit_format = 8bit
channels = mono
[smoothing]
noise_reduction = 0
`

type frame struct {
	bars []byte
	err  string
}

func runCava(ctx context.Context, frames chan<- frame) {
	answer := make(chan bool, 1)
	go func() { answer <- askForSound() }()
	select {
	case allowed := <-answer:
		if !allowed {
			frames <- frame{err: "In System Settings, add this app to System Audio Recording Only, restart jam"}
			return
		}
	case <-ctx.Done():
		return
	}
	config := filepath.Join(os.TempDir(), "jam-cava.conf")
	os.WriteFile(config, fmt.Appendf(nil, cavaConfig, levelCount), 0o600)
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "cava", "-p", config)
	cmd.Stderr = &stderr
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		frames <- frame{err: err.Error()}
		return
	}
	for {
		b := make([]byte, levelCount)
		if _, err := io.ReadFull(out, b); err != nil {
			break
		}
		select {
		case frames <- frame{bars: b}:
		case <-ctx.Done():
		}
	}
	cmd.Wait()
	if ctx.Err() == nil {
		frames <- frame{err: strings.Join(strings.Fields(stderr.String()), " ")}
	}
}
