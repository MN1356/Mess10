package logbuf

import (
	"bytes"
	"strings"
	"sync"
)

// RingWriter is a thread-safe io.Writer keeping the most recent maxLines log lines.
type RingWriter struct {
	mu       sync.Mutex
	maxLines int
	lines    []string
	partial  bytes.Buffer
}

// New creates a RingWriter retaining up to maxLines lines.
func New(maxLines int) *RingWriter {
	if maxLines <= 0 {
		maxLines = 100
	}
	return &RingWriter{maxLines: maxLines}
}

func (r *RingWriter) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.partial.Write(p)
	for {
		line, err := r.partial.ReadString('\n')
		if err != nil {
			r.partial.WriteString(line)
			break
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed != "" {
			r.lines = append(r.lines, trimmed)
			if len(r.lines) > r.maxLines {
				r.lines = r.lines[len(r.lines)-r.maxLines:]
			}
		}
	}
	return len(p), nil
}

// String returns the retained log lines joined by newlines.
func (r *RingWriter) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.lines, "\n")
}
