package shelf

import (
	"strings"
	"testing"

	"shelfmark/internal/mark"
	"shelfmark/internal/span"
)

func items(t *testing.T, texts ...string) []Item {
	t.Helper()
	out := make([]Item, 0, len(texts))
	for i, text := range texts {
		m, err := mark.Parse(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		out = append(out, Item{Position: i + 1, Mark: m, Barcode: "b" + string(rune('1'+i))})
	}
	return out
}

func shelfSpan(t *testing.T, text string) span.Span {
	t.Helper()
	s, err := span.Parse(text)
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return s
}

func counts(report Report) map[string]int {
	out := make(map[string]int)
	for _, f := range report.Findings {
		out[f.Rule]++
	}
	return out
}

func message(report Report, rule string) string {
	for _, f := range report.Findings {
		if f.Rule == rule {
			return f.Message
		}
	}
	return ""
}

func TestAShelfInOrder(t *testing.T) {
	report := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 76 .C66 2001",
		"QA 76.73 .G63 D66 2015",
		"QA 76.73 .G63 K47 2019",
		"QA 76.9 .A43 C67 2009"),
		shelfSpan(t, "QA75 - QA76.95"))
	if !report.Clean() {
		t.Fatalf("this shelf reads in order, got %+v", report.Findings)
	}
	if report.Verdict() != "in order" {
		t.Fatalf("the verdict is %s", report.Verdict())
	}
	if report.Items != 5 {
		t.Fatalf("%d items", report.Items)
	}
	if report.Misfiles() != 0 || report.Notes() != 0 || len(report.Fired()) != 0 {
		t.Fatalf("the report is %+v", report)
	}
	if len(Rules()) != 4 {
		t.Fatalf("there are %d rules", len(Rules()))
	}
	if got := Render(report); !strings.Contains(got, "reads in order") {
		t.Fatalf("Render says %q", got)
	}
}

func TestMisfileInTheMiddle(t *testing.T) {
	report := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 76.73 .G63 K47 2019",
		"QA 76 .C66 2001",
		"QA 76.9 .A43 C67 2009"),
		shelfSpan(t, "QA75 - QA76.95"))
	if counts(report)["order"] != 1 {
		t.Fatalf("one book is out of place, got %+v", report.Findings)
	}
	got := message(report, "order")
	for _, want := range []string{"QA 76 .C66 2001", "QA 76.73 .G63 .K47 2019", "shelves before"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the message %q says nothing about %q", got, want)
		}
	}
	for _, f := range report.Findings {
		if f.Rule == "order" && f.Position != 3 {
			t.Fatalf("the misfile is reported at position %d, want 3", f.Position)
		}
	}
	if report.Verdict() != Misfile {
		t.Fatalf("the verdict is %s", report.Verdict())
	}
	if got := Render(report); !strings.Contains(got, "1 misfiles") {
		t.Fatalf("Render says %q", got)
	}
}

func TestTwoMisfilesInARow(t *testing.T) {
	// Two books swapped into the wrong places in the middle of a bay.
	report := Read(items(t,
		"QA 75 .A11 1990",
		"QA 76.9 .A43 C67 2009",
		"QA 76 .C66 2001",
		"QA 76.5 .B76 1994",
		"QA 76.95 .D45 2011"),
		shelfSpan(t, "QA75 - QA76.95"))
	if counts(report)["order"] != 1 {
		t.Fatalf("got %+v", report.Findings)
	}
	if report.Findings[0].Position != 3 {
		t.Fatalf("the misfile is at position %d", report.Findings[0].Position)
	}
}

func TestRangeRule(t *testing.T) {
	report := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 77 .Z99 2020",
		"QA 76 .C66 2001"),
		shelfSpan(t, "QA75 - QA76.95"))
	if counts(report)["range"] != 1 {
		t.Fatalf("one book is off its shelf, got %+v", report.Findings)
	}
	got := message(report, "range")
	for _, want := range []string{"QA 77 .Z99 2020", "QA 75 - QA 76.95", "outside"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the message %q says nothing about %q", got, want)
		}
	}
}

func TestDuplicateRule(t *testing.T) {
	report := Read(items(t,
		"QA 76 .C66 2001",
		"QA 76 .C66 2001",
		"QA 76.73 .G63 K47 2019"),
		shelfSpan(t, "QA75 - QA76.95"))
	if counts(report)["duplicate"] != 1 {
		t.Fatalf("two copies stand together, got %+v", report.Findings)
	}
	if counts(report)["order"] != 0 {
		t.Fatalf("two copies are not out of order, got %+v", report.Findings)
	}
	got := message(report, "duplicate")
	if !strings.Contains(got, "copy of itself") || !strings.Contains(got, "b1") {
		t.Fatalf("the message is %q", got)
	}
	if report.Verdict() != Note || report.Misfiles() != 0 {
		t.Fatalf("a duplicate is a note, not a misfile: %+v", report)
	}
}

func TestStrayRule(t *testing.T) {
	report := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 76 .C66 2001",
		"TK 5105.888 .B47 2016",
		"QA 76.9 .A43 C67 2009",
		"QA 76.95 .D45 2011"),
		shelfSpan(t, "QA75 - QA76.95"))
	if counts(report)["stray"] != 1 {
		t.Fatalf("one book is from another class, got %+v", report.Findings)
	}
	got := message(report, "stray")
	for _, want := range []string{"TK 5105.888", "class TK", "class QA"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the message %q says nothing about %q", got, want)
		}
	}
	// A stray also breaks the run and sits outside the range.
	if counts(report)["order"] != 1 || counts(report)["range"] != 1 {
		t.Fatalf("a stray breaks the run and the range too, got %+v", report.Findings)
	}
	fired := strings.Join(report.Fired(), ",")
	if fired != "order,range,stray" {
		t.Fatalf("the rules fired in the order %q", fired)
	}
}

func TestMarksAndListing(t *testing.T) {
	given := items(t, "QA 76.9 .A43 C67 2009", "QA 76 .C66 2001")
	pulled := Marks(given)
	if len(pulled) != 2 || pulled[0].String() != "QA 76.9 .A43 .C67 2009" {
		t.Fatalf("Marks gave %+v", pulled)
	}
	listing := Listing(given)
	lines := strings.Split(strings.TrimRight(listing, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("the listing has %d lines:\n%s", len(lines), listing)
	}
	if !strings.Contains(lines[2], "out of order") {
		t.Fatalf("the second book is out of order:\n%s", listing)
	}
	if strings.Contains(lines[1], "out of order") {
		t.Fatalf("the first book cannot be out of order:\n%s", listing)
	}
	if Marks(nil) == nil {
		t.Fatal("an empty shelf still gives an empty list")
	}
}

func TestEmptyShelf(t *testing.T) {
	report := Read(nil, shelfSpan(t, "QA75 - QA76.95"))
	if !report.Clean() || report.Items != 0 {
		t.Fatalf("an empty shelf reads as %+v", report)
	}
}
