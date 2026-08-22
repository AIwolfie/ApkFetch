package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Terminal handles formatted console rendering with colors, tables, boxes, and spinners.
type Terminal struct {
	mu        sync.Mutex
	quiet     bool
	jsonMode  bool
	noColor   bool
	out       io.Writer
	errOut    io.Writer
}

var (
	DefaultTerminal = NewTerminal(os.Stdout, os.Stderr)
)

func NewTerminal(out, errOut io.Writer) *Terminal {
	noColor := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
	return &Terminal{
		out:      out,
		errOut:   errOut,
		noColor:  noColor,
		quiet:    false,
		jsonMode: false,
	}
}

func (t *Terminal) SetQuiet(q bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.quiet = q
}

func (t *Terminal) SetJSON(j bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.jsonMode = j
}

func (t *Terminal) SetNoColor(nc bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.noColor = nc
}

func (t *Terminal) IsJSON() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.jsonMode
}

// ANSI color codes
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Gray    = "\033[90m"
)

func (t *Terminal) color(code, text string) string {
	if t.noColor || t.jsonMode {
		return text
	}
	return code + text + Reset
}

func (t *Terminal) Header(version string) {
	if t.quiet || t.jsonMode {
		return
	}
	fmt.Fprintf(t.out, "%s %s\n", t.color(Cyan+Bold, "◉ APKFetch"), t.color(Gray, version))
}

func (t *Terminal) Banner(version string) {
	if t.quiet || t.jsonMode {
		return
	}
	banner := ` ⣎⣱ ⣀⡀ ⡇⡠ ⣏⡉ ⢀⡀ ⣰⡀ ⢀⣀ ⣇⡀
 ⠇⠸ ⡧⠜ ⠏⠢ ⠇  ⠣⠭ ⠘⠤ ⠣⠤ ⠇⠸`
	fmt.Fprintln(t.out, t.color(Cyan+Bold, banner))
	fmt.Fprintf(t.out, " %s %s\n\n", t.color(White+Bold, "APKFetch"), t.color(Gray, version))
}

func (t *Terminal) Step(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	fmt.Fprintf(t.out, "  %s %s\n", t.color(Blue, "→"), msg)
}

func (t *Terminal) Success(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	fmt.Fprintf(t.out, "  %s %s\n", t.color(Green+Bold, "✓"), msg)
}

func (t *Terminal) Warn(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	fmt.Fprintf(t.out, "  %s %s\n", t.color(Yellow+Bold, "!"), msg)
}

func (t *Terminal) Error(msg string) {
	if t.jsonMode {
		t.JSON(map[string]string{"error": msg})
		return
	}
	fmt.Fprintf(t.errOut, "%s %s\n", t.color(Red+Bold, "Error:"), msg)
}

func (t *Terminal) ErrorDetails(msg, details string) {
	if t.jsonMode {
		t.JSON(map[string]string{"error": msg, "details": details})
		return
	}
	fmt.Fprintf(t.errOut, "%s %s\n", t.color(Red+Bold, "Error:"), msg)
	if details != "" {
		fmt.Fprintf(t.errOut, "%s\n  %s\n", t.color(Dim, "Details:"), details)
	}
}

func (t *Terminal) Info(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	fmt.Fprintln(t.out, msg)
}

func (t *Terminal) PrintBox(title string, rows [][2]string) {
	if t.quiet || t.jsonMode {
		return
	}

	maxKeyLen := 0
	maxValLen := 0
	for _, r := range rows {
		if len(r[0]) > maxKeyLen {
			maxKeyLen = len(r[0])
		}
		if len(r[1]) > maxValLen {
			maxValLen = len(r[1])
		}
	}

	width := maxKeyLen + maxValLen + 5
	if len(title) > width-4 {
		width = len(title) + 4
	}
	if width < 45 {
		width = 45
	}

	topBorder := "┌" + strings.Repeat("─", width-2) + "┐"
	midBorder := "├" + strings.Repeat("─", width-2) + "┤"
	botBorder := "└" + strings.Repeat("─", width-2) + "┘"

	fmt.Fprintln(t.out, t.color(Cyan, topBorder))
	titlePad := width - 3 - len(title)
	if titlePad < 0 {
		titlePad = 0
	}
	fmt.Fprintf(t.out, "│ %s%s│\n", t.color(Bold, title), strings.Repeat(" ", titlePad))
	fmt.Fprintln(t.out, t.color(Cyan, midBorder))

	for _, r := range rows {
		key := r[0]
		val := r[1]
		pad := width - 4 - len(key) - len(val)
		if pad < 1 {
			pad = 1
		}
		fmt.Fprintf(t.out, "│ %s%s%s │\n", t.color(Dim, key), strings.Repeat(" ", pad), val)
	}

	fmt.Fprintln(t.out, t.color(Cyan, botBorder))
}

func (t *Terminal) JSON(v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(t.errOut, "{\"error\": \"json serialization failed: %s\"}\n", err.Error())
		return
	}
	fmt.Fprintln(t.out, string(data))
}

// Spinner provides an animated CLI indicator for background tasks.
type Spinner struct {
	term   *Terminal
	msg    string
	stopCh chan struct{}
	doneCh chan struct{}
	mu     sync.Mutex
	active bool
}

func (t *Terminal) StartSpinner(msg string) *Spinner {
	s := &Spinner{
		term:   t,
		msg:    msg,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
		active: true,
	}

	if t.quiet || t.jsonMode {
		return s
	}

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	go func() {
		defer close(s.doneCh)
		idx := 0
		for {
			select {
			case <-s.stopCh:
				fmt.Fprintf(t.out, "\r\033[K")
				return
			case <-time.After(80 * time.Millisecond):
				s.mu.Lock()
				m := s.msg
				s.mu.Unlock()
				frame := frames[idx%len(frames)]
				fmt.Fprintf(t.out, "\r  %s %s", t.color(Cyan, frame), m)
				idx++
			}
		}
	}()

	return s
}

func (s *Spinner) Update(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msg = msg
}

func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.active = false
	s.mu.Unlock()

	if s.term.quiet || s.term.jsonMode {
		return
	}

	close(s.stopCh)
	<-s.doneCh
}

func (s *Spinner) Success(msg string) {
	s.Stop()
	s.term.Success(msg)
}

func (s *Spinner) Error(msg string) {
	s.Stop()
	s.term.Error(msg)
}
