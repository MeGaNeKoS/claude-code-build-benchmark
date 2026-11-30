package harness

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
)

type LogBuffer struct {
	mu      sync.Mutex
	buffer  bytes.Buffer
	written chan struct{}
}

func NewLogBuffer() *LogBuffer {
	return &LogBuffer{written: make(chan struct{}, 1)}
}

func (b *LogBuffer) Write(line []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := b.buffer.Write(line)
	select {
	case b.written <- struct{}{}:
	default:
	}
	return n, err
}

func (b *LogBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buffer.Reset()
}

func (b *LogBuffer) Text() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

func (b *LogBuffer) Entries(t *testing.T) []map[string]any {
	t.Helper()
	var entries []map[string]any
	decoder := json.NewDecoder(bytes.NewReader([]byte(b.Text())))
	for decoder.More() {
		var entry map[string]any
		if err := decoder.Decode(&entry); err != nil {
			t.Fatalf("log line is not JSON: %v", err)
		}
		entries = append(entries, entry)
	}
	return entries
}
