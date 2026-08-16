// Package label turns call numbers into spine labels.
//
// A spine label is narrow, so the call number is stacked: the location lines the
// collection puts on every label, then the class letters, the class number, each
// cutter, the year and finally the work marks. Labels are printed in long runs, so
// the lines of one label are assembled in a buffer the sheet reuses.
package label

import (
	"fmt"
	"strings"

	"shelfmark/internal/mark"
)

// Width is how many characters fit across a spine label.
const Width = 10

// scratchRoom is how many lines the assembly buffer is sized for: three location
// lines and the six a call number can break into.
const scratchRoom = 9

// Label is one printed spine label.
type Label struct {
	Mark  mark.Mark
	Lines []string
}

// Height is how many lines the label needs.
func (l Label) Height() int { return len(l.Lines) }

// Overflow lists the lines that do not fit across the label.
func (l Label) Overflow() []string {
	var out []string
	for _, line := range l.Lines {
		if len(line) > Width {
			out = append(out, line)
		}
	}
	return out
}

// Render draws the label inside a box, the way a proof sheet shows it.
func (l Label) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "+%s+\n", strings.Repeat("-", Width))
	for _, line := range l.Lines {
		text := line
		if len(text) > Width {
			text = text[:Width]
		}
		fmt.Fprintf(&b, "|%-*s|\n", Width, text)
	}
	fmt.Fprintf(&b, "+%s+\n", strings.Repeat("-", Width))
	return b.String()
}

// Sheet prints a run of labels for one collection.
type Sheet struct {
	location []string
	scratch  []string
	labels   []Label
}

// NewSheet starts a run of labels, with location lines that go on every one.
func NewSheet(location ...string) *Sheet {
	kept := make([]string, 0, len(location))
	for _, line := range location {
		if strings.TrimSpace(line) == "" {
			continue
		}
		kept = append(kept, strings.ToUpper(strings.TrimSpace(line)))
	}
	return &Sheet{location: kept, scratch: make([]string, 0, scratchRoom)}
}

// Location lists the lines that go on every label of this run.
func (s *Sheet) Location() []string {
	out := make([]string, len(s.location))
	copy(out, s.location)
	return out
}

// Add prints one label onto the sheet and returns it.
func (s *Sheet) Add(m mark.Mark) Label {
	s.scratch = s.scratch[:0]
	s.scratch = append(s.scratch, s.location...)
	s.scratch = append(s.scratch, m.Lines()...)
	lines := make([]string, len(s.scratch))
	copy(lines, s.scratch)
	printed := Label{Mark: m, Lines: lines}
	s.labels = append(s.labels, printed)
	return printed
}

// Labels lists the labels printed so far.
func (s *Sheet) Labels() []Label {
	out := make([]Label, len(s.labels))
	copy(out, s.labels)
	return out
}

// Count is how many labels have been printed.
func (s *Sheet) Count() int { return len(s.labels) }

// Render draws every label on the sheet.
func (s *Sheet) Render() string {
	var b strings.Builder
	for _, printed := range s.labels {
		b.WriteString(printed.Render())
	}
	fmt.Fprintf(&b, "%d labels, %d lines\n", len(s.labels), s.lineCount())
	return b.String()
}

func (s *Sheet) lineCount() int {
	total := 0
	for _, printed := range s.labels {
		total += printed.Height()
	}
	return total
}

// Flat prints the sheet as one line per label, which is what a label printer is
// fed.
func (s *Sheet) Flat() string {
	var b strings.Builder
	for _, printed := range s.labels {
		fmt.Fprintf(&b, "%-30s %s\n", printed.Mark, strings.Join(printed.Lines, "/"))
	}
	return b.String()
}

// Wrap prints a single label with no location lines.
func Wrap(m mark.Mark) Label {
	return NewSheet().Add(m)
}
