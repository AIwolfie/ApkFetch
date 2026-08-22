package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Terminal handles formatted console rendering with colors, tables, boxes, and spinners.
type Terminal struct {
	mu       sync.Mutex
	quiet    bool
	jsonMode bool
	noColor  bool
	isUTF8   bool
	out      io.Writer
	errOut   io.Writer
}

var (
	DefaultTerminal = NewTerminal(os.Stdout, os.Stderr)
)

func NewTerminal(out, errOut io.Writer) *Terminal {
	noColor := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
	
	isUTF8 := true
	if runtime.GOOS == "windows" {
		if os.Getenv("WT_SESSION") == "" && os.Getenv("ANSICON") == "" && os.Getenv("ConEmuPID") == "" {
			isUTF8 = false
		}
	}

	return &Terminal{
		out:      out,
		errOut:   errOut,
		noColor:  noColor,
		isUTF8:   isUTF8,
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
	bullet := "*"
	if t.isUTF8 {
		bullet = "Ã¢â€”â€°"
	}
	fmt.Fprintf(t.out, "%s %s\n", t.color(Cyan+Bold, bullet+" APKFetch"), t.color(Gray, version))
}

func (t *Terminal) Step(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	arr := "->"
	if t.isUTF8 {
		arr = "Ã¢â€ â€™"
	}
	fmt.Fprintf(t.out, "  %s %s\n", t.color(Blue, arr), msg)
}

func (t *Terminal) Success(msg string) {
	if t.quiet || t.jsonMode {
		return
	}
	check := "[OK]"
	if t.isUTF8 {
		check = "Ã¢Å“â€œ"
	}
	fmt.Fprintf(t.out, "  %s %s\n", t.color(Green+Bold, check), msg)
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

	var topBorder, midBorder, botBorder, vert string
	if t.isUTF8 {
		topBorder = "Ã¢â€Å’" + strings.Repeat("Ã¢â€â‚¬", width-2) + "Ã¢â€Â"
		midBorder = "Ã¢â€Å“" + strings.Repeat("Ã¢â€â‚¬", width-2) + "Ã¢â€Â¤"
		botBorder = "Ã¢â€â€" + strings.Repeat("Ã¢â€â‚¬", width-2) + "Ã¢â€Ëœ"
		vert = "Ã¢â€â€š"
	} else {
		topBorder = "+" + strings.Repeat("-", width-2) + "+"
		midBorder = "+" + strings.Repeat("-", width-2) + "+"
		botBorder = "+" + strings.Repeat("-", width-2) + "+"
		vert = "|"
	}

	fmt.Fprintln(t.out, t.color(Cyan, topBorder))
	titlePad := width - 3 - len(title)
	if titlePad < 0 {
		titlePad = 0
	}
	fmt.Fprintf(t.out, "%s %s%s%s\n", vert, t.color(Bold, title), strings.Repeat(" ", titlePad), vert)
	fmt.Fprintln(t.out, t.color(Cyan, midBorder))

	for _, r := range rows {
		key := r[0]
		val := r[1]
		pad := width - 4 - len(key) - len(val)
		if pad < 1 {
			pad = 1
		}
		fmt.Fprintf(t.out, "%s %s%s%s %s\n", vert, t.color(Dim, key), strings.Repeat(" ", pad), val, vert)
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

	frames := []string{"-", "\\", "|", "/"}
	if t.isUTF8 {
		frames = []string{"Ã¢Â â€¹", "Ã¢Â â„¢", "Ã¢Â Â¹", "Ã¢Â Â¸", "Ã¢Â Â¼", "Ã¢Â Â´", "Ã¢Â Â¦", "Ã¢Â Â§", "Ã¢Â â€¡", "Ã¢Â Â"}
	}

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
