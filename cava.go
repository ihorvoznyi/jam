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
`

type frame struct {
	bars []byte
	err  string
}

func runCava(ctx context.Context, bars int, frames chan<- frame) {
	config := filepath.Join(os.TempDir(), "jam-cava.conf")
	os.WriteFile(config, fmt.Appendf(nil, cavaConfig, bars), 0o600)
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "cava", "-p", config)
	cmd.Stderr = &stderr
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		frames <- frame{err: err.Error()}
		return
	}
	for {
		b := make([]byte, bars)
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
		msg := strings.Join(strings.Fields(stderr.String()), " ")
		if strings.Contains(msg, "permissions missing") {
			msg = "Allow audio recording for this terminal in System Settings, then restart jam"
		}
		frames <- frame{err: msg}
	}
}
