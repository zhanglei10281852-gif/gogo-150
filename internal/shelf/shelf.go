// Package shelf reads a shelf the way a shelver does: walking along it in the
// order the books actually stand and reporting whatever is wrong.
//
// Four things are worth reporting. An item that shelves before the item to its
// left is misfiled. An item outside the range the shelf is labelled with is on
// the wrong shelf. Two neighbours with the same call number are a duplicate, and
// an item from another class letter group is a stray.
package shelf

import (
	"fmt"
	"sort"
	"strings"

	"shelfmark/internal/mark"
	"shelfmark/internal/order"
	"shelfmark/internal/span"
)

// Severities.
const (
	// Misfile marks something that has to be moved.
	Misfile = "misfile"
	// Note marks something worth a second look.
	Note = "note"
)

// Item is one book as it stands on the shelf.
type Item struct {
	Position int
	Mark     mark.Mark
	Barcode  string
}

// Finding is one thing the shelf reader noticed.
type Finding struct {
	Rule     string
	Severity string
	Message  string
	Position int
}

// Report is everything the shelf reader found.
type Report struct {
	Findings []Finding
	Items    int
	Shelf    span.Span
}

// Rules lists the rule names in the order they are applied.
func Rules() []string { return []string{"order", "range", "duplicate", "stray"} }

// Clean reports whether the shelf reads correctly.
func (r Report) Clean() bool { return len(r.Findings) == 0 }

// Misfiles counts the findings that have to be moved.
func (r Report) Misfiles() int { return r.count(Misfile) }

// Notes counts the findings worth a second look.
func (r Report) Notes() int { return r.count(Note) }

func (r Report) count(severity string) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == severity {
			n++
		}
	}
	return n
}

// Verdict is the highest severity present, or "in order".
func (r Report) Verdict() string {
	if r.Misfiles() > 0 {
		return Misfile
	}
	if r.Notes() > 0 {
		return Note
	}
	return "in order"
}

// Fired lists the rules that produced at least one finding.
func (r Report) Fired() []string {
	var out []string
	for _, rule := range Rules() {
		for _, f := range r.Findings {
			if f.Rule == rule {
				out = append(out, rule)
				break
			}
		}
	}
	return out
}

// Read walks a shelf and reports on it.
func Read(items []Item, shelf span.Span) Report {
	report := Report{Items: len(items), Shelf: shelf}
	report.Findings = append(report.Findings, orderRule(items)...)
	report.Findings = append(report.Findings, rangeRule(items, shelf)...)
	report.Findings = append(report.Findings, duplicateRule(items)...)
	report.Findings = append(report.Findings, strayRule(items, shelf)...)
	sortFindings(report.Findings)
	return report
}

// orderRule walks the whole shelf and reports every item that shelves before the
// one to its left.
func orderRule(items []Item) []Finding {
	var out []Finding
	for i := 1; i < len(items)-1; i++ {
		left, right := items[i-1], items[i]
		if order.Compare(right.Mark, left.Mark) >= 0 {
			continue
		}
		out = append(out, Finding{
			Rule: "order", Severity: Misfile, Position: right.Position,
			Message: fmt.Sprintf("%s stands after %s but shelves before it",
				right.Mark, left.Mark),
		})
	}
	return out
}

func rangeRule(items []Item, shelf span.Span) []Finding {
	var out []Finding
	for _, item := range items {
		if shelf.Contains(item.Mark) {
			continue
		}
		out = append(out, Finding{
			Rule: "range", Severity: Misfile, Position: item.Position,
			Message: fmt.Sprintf("%s is outside the %s this shelf is labelled with",
				item.Mark, shelf),
		})
	}
	return out
}

func duplicateRule(items []Item) []Finding {
	var out []Finding
	for i := 1; i < len(items); i++ {
		if !order.Equal(items[i-1].Mark, items[i].Mark) {
			continue
		}
		out = append(out, Finding{
			Rule: "duplicate", Severity: Note, Position: items[i].Position,
			Message: fmt.Sprintf("%s stands next to a copy of itself, barcodes %s and %s",
				items[i].Mark, items[i-1].Barcode, items[i].Barcode),
		})
	}
	return out
}

func strayRule(items []Item, shelf span.Span) []Finding {
	var out []Finding
	for _, item := range items {
		if item.Mark.Class == shelf.Class() {
			continue
		}
		out = append(out, Finding{
			Rule: "stray", Severity: Note, Position: item.Position,
			Message: fmt.Sprintf("%s is class %s on a shelf of class %s",
				item.Mark, item.Mark.Class, shelf.Class()),
		})
	}
	return out
}

func sortFindings(findings []Finding) {
	rank := make(map[string]int, len(Rules()))
	for i, rule := range Rules() {
		rank[rule] = i
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if rank[findings[i].Rule] != rank[findings[j].Rule] {
			return rank[findings[i].Rule] < rank[findings[j].Rule]
		}
		return findings[i].Position < findings[j].Position
	})
}

// Marks pulls the call numbers off a shelf in the order they stand.
func Marks(items []Item) []mark.Mark {
	out := make([]mark.Mark, 0, len(items))
	for _, item := range items {
		out = append(out, item.Mark)
	}
	return out
}

// Render prints a shelf reader's report.
func Render(report Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d items on %s, verdict %s\n", report.Items, report.Shelf, report.Verdict())
	if report.Clean() {
		fmt.Fprintf(&b, "the shelf reads in order\n")
		return b.String()
	}
	fmt.Fprintf(&b, "%d misfiles, %d notes, rules %s\n",
		report.Misfiles(), report.Notes(), strings.Join(report.Fired(), ", "))
	for _, f := range report.Findings {
		fmt.Fprintf(&b, "  %-7s %-9s position %2d  %s\n", f.Severity, f.Rule, f.Position, f.Message)
	}
	return b.String()
}

// Listing prints a shelf as it stands, marking where it goes out of order.
func Listing(items []Item) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%3s %-28s %-10s %s\n", "pos", "call number", "barcode", "")
	for i, item := range items {
		flag := ""
		if i > 0 && order.Compare(item.Mark, items[i-1].Mark) < 0 {
			flag = "<- out of order"
		}
		fmt.Fprintf(&b, "%3d %-28s %-10s %s\n", item.Position, item.Mark, item.Barcode, flag)
	}
	return b.String()
}
