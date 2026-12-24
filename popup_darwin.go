package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/term"
)

//go:embed popup_darwin.js
var popupScript string

func popupMode() bool {
	return os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == "" &&
		os.Getenv("TERM") != "dumb" && term.IsTerminal(int(os.Stdin.Fd())) &&
		term.IsTerminal(int(os.Stdout.Fd())) && term.IsTerminal(int(os.Stderr.Fd()))
}

func schedulePopup(args []string, now time.Time, p plan) error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	// Reuse the original reference time, even if startup crosses midnight.
	cmd.Env = append(os.Environ(), workerStart+"="+now.Format(time.RFC3339Nano))
	if err := cmd.Start(); err != nil {
		return err
	}
	if p.target.After(now) {
		fmt.Fprintf(os.Stderr, "Scheduled for %s. Cancel with: kill %d\n", p.target.Format("2006-01-02 15:04:05"), cmd.Process.Pid)
	}
	return cmd.Process.Release()
}

type popupFrame struct {
	Text string   `json:"text"`
	Runs [][3]int `json:"runs"`
}

// Frame text is ASCII, so its byte offsets also index the AppKit string.
func (c *canvas) popupFrame(color bool) popupFrame {
	text := make([]byte, 0, (c.w+1)*c.h)
	runs := make([][3]int, 0, 32)
	for i, cell := range c.buf {
		if i > 0 && i%c.w == 0 {
			text = append(text, '\n')
		}
		if cell.ch == 0 || cell.ch == ' ' {
			text = append(text, ' ')
			continue
		}
		ink := cell.ink
		if !color {
			ink = 97
		}
		if n := len(runs); n > 0 && runs[n-1][2] == ink {
			runs[n-1][1] = len(text) + 1 - runs[n-1][0]
		} else {
			runs = append(runs, [3]int{len(text), 1, ink})
		}
		text = append(text, cell.ch)
	}
	return popupFrame{string(text), runs}
}

func showPopup(ctx context.Context, p plan) error {
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", popupScript)
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		input.Close()
		return err
	}
	encoder := json.NewEncoder(input)
	color := os.Getenv("NO_COLOR") == ""
	var c canvas
	for start := time.Now(); ; {
		elapsed := time.Since(start)
		c.reset(62, 19)
		c.frame(p, 0, elapsed.Seconds(), time.Now())
		if err := encoder.Encode(c.popupFrame(color)); err != nil {
			// Closing the panel early closes its input stream.
			break
		}
		if !timer(ctx, min(time.Second/20, p.length-time.Since(start))) || time.Since(start) >= p.length {
			break
		}
	}
	input.Close()
	return cmd.Wait()
}
