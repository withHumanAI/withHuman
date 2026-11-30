package jsonrpc

import (
	"bytes"
	"errors"
	"testing"
)

type failingWriter struct {
	calls  int
	failAt int
	err    error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}

func TestWriteJSONReportsWriteErrors(t *testing.T) {
	for _, name := range []string{"frame", "newline"} {
		t.Run(name, func(t *testing.T) {
			failAt := 1
			if name == "newline" {
				failAt = 2
			}
			want := errors.New("pipe write failed")
			writer := &failingWriter{failAt: failAt, err: want}
			if err := NewLineWriter(writer).WriteJSON(Notification("initialized", nil)); !errors.Is(err, want) {
				t.Fatalf("WriteJSON error = %v, want %v", err, want)
			}
			if writer.calls != failAt {
				t.Fatalf("made %d writes, want to stop at failed write %d", writer.calls, failAt)
			}
		})
	}
}

func TestWriteJSONFramesMessage(t *testing.T) {
	var output bytes.Buffer
	if err := NewLineWriter(&output).WriteJSON(Notification("initialized", nil)); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "{\"jsonrpc\":\"2.0\",\"method\":\"initialized\"}\n"; got != want {
		t.Fatalf("frame = %q, want %q", got, want)
	}
}
