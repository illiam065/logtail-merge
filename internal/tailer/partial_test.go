package tailer

import (
	"io"
	"testing"
)

func TestFinalLineWithoutNewline(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "e.log", "2024-03-01T10:00:00Z first\n2024-03-01T10:00:01Z last")
	source := open(t, path, true)
	line, err := source.Next(DefaultLayouts)
	if err != nil {
		t.Fatalf("first next: %v", err)
	}
	if line.Text != "2024-03-01T10:00:00Z first" {
		t.Fatalf("first text = %q", line.Text)
	}
	line, err = source.Next(DefaultLayouts)
	if err != nil {
		t.Fatalf("second next: %v", err)
	}
	if line.Text != "2024-03-01T10:00:01Z last" {
		t.Fatalf("second text = %q", line.Text)
	}
	if _, err := source.Next(DefaultLayouts); err != io.EOF {
		t.Fatalf("want io.EOF, got %v", err)
	}
}
