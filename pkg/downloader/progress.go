package downloader

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// ProgressBar renders a clean, modern CLI download progress bar with speed and ETA.
type ProgressBar struct {
	mu           sync.Mutex
	title        string
	totalBytes   int64
	currentBytes int64
	startTime    time.Time
	lastTime     time.Time
	lastBytes    int64
	speed        float64 // bytes per second
	writer       io.Writer
	finished     bool
	quiet        bool
}

func NewProgressBar(title string, totalBytes int64, writer io.Writer, quiet bool) *ProgressBar {
	now := time.Now()
	return &ProgressBar{
		title:        title,
		totalBytes:   totalBytes,
		currentBytes: 0,
		startTime:    now,
		lastTime:     now,
		lastBytes:    0,
		writer:       writer,
		quiet:        quiet,
	}
}

func (p *ProgressBar) Update(current int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.quiet || p.finished {
		return
	}

	p.currentBytes = current
	now := time.Now()
	elapsed := now.Sub(p.lastTime).Seconds()

	if elapsed >= 0.1 || current == p.totalBytes {
		bytesDiff := current - p.lastBytes
		if elapsed > 0 {
			currentSpeed := float64(bytesDiff) / elapsed
			if p.speed == 0 {
				p.speed = currentSpeed
			} else {
				// Smooth exponential moving average
				p.speed = 0.7*p.speed + 0.3*currentSpeed
			}
		}
		p.lastTime = now
		p.lastBytes = current
		p.render()
	}
}

func (p *ProgressBar) render() {
	width := 32
	percent := 0.0
	if p.totalBytes > 0 {
		percent = float64(p.currentBytes) / float64(p.totalBytes)
		if percent > 1.0 {
			percent = 1.0
		}
	}

	filled := int(percent * float64(width))
	if filled > width {
		filled = width
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

	// Format sizes and speed
	currFormatted := FormatBytes(p.currentBytes)
	totFormatted := FormatBytes(p.totalBytes)
	speedFormatted := FormatBytes(int64(p.speed)) + "/s"

	// Format percentage
	pctStr := fmt.Sprintf("%3.0f%%", percent*100)

	// Render line
	fmt.Fprintf(p.writer, "\r  %s  %s  %s / %s  %s", bar, pctStr, currFormatted, totFormatted, speedFormatted)
}

func (p *ProgressBar) Finish() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.quiet || p.finished {
		return
	}

	p.finished = true
	p.currentBytes = p.totalBytes
	p.render()
	fmt.Fprintln(p.writer)
}

// FormatBytes formats byte count into human-readable representation.
func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
