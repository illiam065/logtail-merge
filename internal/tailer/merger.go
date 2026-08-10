package tailer

import "io"

// Merger performs a k-way merge over several sources by timestamp.
type Merger struct {
	sources []*Source
	layouts []string
	head    []*Line
}

// NewMerger primes each source with one buffered line.
func NewMerger(sources []*Source, layouts []string) (*Merger, error) {
	m := &Merger{sources: sources, layouts: layouts, head: make([]*Line, len(sources))}
	if err := m.Refresh(); err != nil {
		return nil, err
	}
	return m, nil
}

// Refresh retries every source that has no buffered line. In follow mode
// call it between drains to pick up newly appended records.
func (m *Merger) Refresh() error {
	for i, source := range m.sources {
		if m.head[i] != nil {
			continue
		}
		line, err := source.Next(m.layouts)
		if err == io.EOF {
			continue
		}
		if err != nil {
			return err
		}
		m.head[i] = &line
	}
	return nil
}

// Next returns the oldest buffered line and refills that source.
func (m *Merger) Next() (Line, error) {
	best := -1
	for i, head := range m.head {
		if head == nil {
			continue
		}
		if best < 0 || head.Time.Before(m.head[best].Time) {
			best = i
		}
	}
	if best < 0 {
		return Line{}, io.EOF
	}
	out := *m.head[best]
	line, err := m.sources[best].Next(m.layouts)
	if err != nil {
		m.head[best] = nil
	} else {
		m.head[best] = &line
	}
	return out, nil
}
