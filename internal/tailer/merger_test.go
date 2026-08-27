package tailer

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func open(t *testing.T, path string, fromStart bool) *Source {
	t.Helper()
	source, err := Open(path, fromStart)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { source.Close() })
	return source
}

func TestParseLine(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want time.Time
		ok   bool
	}{
		{"rfc3339", "2024-03-01T10:00:00Z alpha", time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC), true},
		{"space separated", "2024-03-01 10:00:01.250 beta", time.Date(2024, 3, 1, 10, 0, 1, 250000000, time.UTC), true},
		{"no timestamp", "plain text line", time.Time{}, false},
		{"blank", "   ", time.Time{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			line, err := ParseLine("a.log", tc.raw, DefaultLayouts)
			if !tc.ok {
				if err == nil {
					t.Fatalf("expected an error, got %+v", line)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !line.Time.Equal(tc.want) {
				t.Fatalf("time = %v, want %v", line.Time, tc.want)
			}
			if line.Source != "a.log" {
				t.Fatalf("source = %q, want a.log", line.Source)
			}
		})
	}
}

func TestMergerOrdersByTimestamp(t *testing.T) {
	dir := t.TempDir()
	a := open(t, write(t, dir, "a.log", "2024-03-01T10:00:00Z a1\n2024-03-01T10:00:03Z a2\n"), true)
	b := open(t, write(t, dir, "b.log", "2024-03-01T10:00:01Z b1\n2024-03-01T10:00:02Z b2\n"), true)
	merger, err := NewMerger([]*Source{a, b}, DefaultLayouts)
	if err != nil {
		t.Fatalf("new merger: %v", err)
	}
	var got []string
	for {
		line, err := merger.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("next: %v", err)
		}
		got = append(got, line.Text)
	}
	want := []string{
		"2024-03-01T10:00:00Z a1",
		"2024-03-01T10:00:01Z b1",
		"2024-03-01T10:00:02Z b2",
		"2024-03-01T10:00:03Z a2",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines %v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSourceSkipsUntimestampedLines(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "d.log", "garbage\n2024-03-01T10:00:00Z keep\nmore garbage\n")
	source := open(t, path, true)
	line, err := source.Next(DefaultLayouts)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if line.Text != "2024-03-01T10:00:00Z keep" {
		t.Fatalf("text = %q", line.Text)
	}
	if _, err := source.Next(DefaultLayouts); err != io.EOF {
		t.Fatalf("want io.EOF, got %v", err)
	}
}

func TestRefreshPicksUpAppends(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "c.log", "")
	merger, err := NewMerger([]*Source{open(t, path, false)}, DefaultLayouts)
	if err != nil {
		t.Fatalf("new merger: %v", err)
	}
	if _, err := merger.Next(); err != io.EOF {
		t.Fatalf("want io.EOF before any append, got %v", err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open for append: %v", err)
	}
	if _, err := file.WriteString("2024-03-01T10:00:05Z late\n"); err != nil {
		t.Fatalf("append: %v", err)
	}
	file.Close()
	if err := merger.Refresh(); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	line, err := merger.Next()
	if err != nil {
		t.Fatalf("next after refresh: %v", err)
	}
	if line.Text != "2024-03-01T10:00:05Z late" {
		t.Fatalf("text = %q", line.Text)
	}
}
