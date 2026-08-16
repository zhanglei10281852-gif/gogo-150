// Package span handles the call number ranges a shelf, a bay or a whole
// collection is labelled with.
//
// A range is written the way it is on the end of a shelf: two call numbers with a
// dash between them. A range with nothing after the dash runs on to the end of
// the collection, which is how the last shelf of a run is labelled.
package span

import (
	"fmt"
	"strings"

	"shelfmark/internal/mark"
	"shelfmark/internal/order"
	"shelfmark/internal/schedule"
)

// Span is a call number range.
type Span struct {
	From mark.Mark
	To   mark.Mark
	Open bool
	Raw  string
}

// Parse reads a range such as QA75 - QA76.95, or QA75 - for a range with no
// upper bound.
func Parse(text string) (Span, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Span{}, fmt.Errorf("a range cannot be empty")
	}
	cut := strings.Index(trimmed, "-")
	if cut < 0 {
		return Span{}, fmt.Errorf("a range needs a dash between its two call numbers, got %q", trimmed)
	}
	left := strings.TrimSpace(trimmed[:cut])
	right := strings.TrimSpace(trimmed[cut+1:])
	from, err := mark.Parse(left)
	if err != nil {
		return Span{}, fmt.Errorf("the start of the range: %v", err)
	}
	out := Span{From: from, Raw: trimmed}
	if right == "" {
		out.Open = true
		return out, nil
	}
	to, err := mark.Parse(right)
	if err != nil {
		return Span{}, fmt.Errorf("the end of the range: %v", err)
	}
	if order.Compare(from, to) > 0 {
		return Span{}, fmt.Errorf("the range runs backwards: %s shelves after %s", from, to)
	}
	out.To = to
	return out, nil
}

// Contains reports whether a call number belongs on this shelf. Both bounds are
// read only as far as they are written, so a shelf labelled QA75 - QA76.95 holds
// everything from QA75 up to and including everything that starts QA76.95.
func (s Span) Contains(m mark.Mark) bool {
	if order.CompareBound(m, s.From) < 0 {
		return false
	}
	if s.Open {
		return true
	}
	return order.CompareBound(m, s.To) <= 0
}

// Overlaps reports whether two ranges share any shelf space.
func (s Span) Overlaps(other Span) bool {
	if s.Open && other.Open {
		return true
	}
	if s.Open {
		return order.Compare(other.To, s.From) >= 0
	}
	if other.Open {
		return order.Compare(s.To, other.From) >= 0
	}
	return order.Compare(s.From, other.To) <= 0 && order.Compare(other.From, s.To) <= 0
}

// Class is the class letter group the range starts in.
func (s Span) Class() string { return s.From.Class }

// Subject is what the schedules call the class this range starts in. A local
// collection uses letters that are not in the schedules, and reads as such.
func (s Span) Subject() string {
	class := schedule.Of(s.From.Class)
	if class == nil {
		return "not in the schedules"
	}
	return class.Subject
}

// String prints the range the way it is written on the shelf end.
func (s Span) String() string {
	if s.Open {
		return s.From.String() + " -"
	}
	return s.From.String() + " - " + s.To.String()
}

// Describe prints the range with its subject.
func (s Span) Describe() string {
	return fmt.Sprintf("%s (%s: %s)", s, s.Class(), s.Subject())
}
