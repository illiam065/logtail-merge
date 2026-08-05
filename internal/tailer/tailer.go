// Package tailer reads timestamped log lines from several files and merges
// them into one stream ordered by the leading timestamp of each line.
package tailer

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

// DefaultLayouts are the timestamp formats tried in order. The first
// whitespace-separated field is tried first, then the first two fields.
var DefaultLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
}

// ErrNoTimestamp is returned when a line carries no recognisable prefix.
var ErrNoTimestamp = errors.New("tailer: no parseable timestamp prefix")

// Line is a single log record with the timestamp pulled out of its prefix.
type Line struct {
	Source string
	Time   time.Time
	Text   string
}

// ParseLine pulls a leading timestamp from raw and returns the record.
func ParseLine(source, raw string, layouts []string) (Line, error) {
	trimmed := strings.TrimRight(raw, "\r\n")
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return Line{}, ErrNoTimestamp
	}
	candidates := []string{fields[0]}
	if len(fields) > 1 {
		candidates = append(candidates, fields[0]+" "+fields[1])
	}
	for _, candidate := range candidates {
		for _, layout := range layouts {
			ts, err := time.Parse(layout, candidate)
			if err == nil {
				return Line{Source: source, Time: ts, Text: trimmed}, nil
			}
		}
	}
	return Line{}, ErrNoTimestamp
}

// Source is one open log file and its read cursor.
type Source struct {
	Path   string
	file   *os.File
	reader *bufio.Reader
}

// Open opens path. Unless fromStart is set the cursor is placed at the end
// of the file so only newly appended lines are returned.
func Open(path string, fromStart bool) (*Source, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	if !fromStart {
		if _, err := file.Seek(0, io.SeekEnd); err != nil {
			file.Close()
			return nil, err
		}
	}
	return &Source{Path: path, file: file, reader: bufio.NewReaderSize(file, 64*1024)}, nil
}

// Close releases the underlying file handle.
func (s *Source) Close() error {
	return s.file.Close()
}

// Next returns the next line that carries a timestamp. Records without one
// are skipped. It returns io.EOF when nothing is available right now.
func (s *Source) Next(layouts []string) (Line, error) {
	for {
		raw, err := s.reader.ReadString('\n')
		if raw != "" {
			if line, perr := ParseLine(s.Path, raw, layouts); perr == nil {
				return line, nil
			}
		}
		if err != nil {
			return Line{}, err
		}
	}
}
