package chat

import (
	"bytes"
	"testing"
)

func TestWriteStreamEventUsesOneJSONLine(t *testing.T) {
	var buf bytes.Buffer
	err := writeStreamEvent(&buf, StreamEvent{Type: "token", Content: "Xin"})
	if err != nil {
		t.Fatalf("writeStreamEvent returned %v", err)
	}
	if got, want := buf.String(), "{\"type\":\"token\",\"content\":\"Xin\"}\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
