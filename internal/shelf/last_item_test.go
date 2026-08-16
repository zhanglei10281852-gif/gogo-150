package shelf

import (
	"strings"
	"testing"
)

// TestTheLastItemOnAShelfIsRead covers the end of the shelf. A shelver works
// along a bay and puts the book back wherever there is room, so the far end is
// exactly where a stray ends up, and it has to be compared with the book to its
// left like every other one.
func TestTheLastItemOnAShelfIsRead(t *testing.T) {
	span := shelfSpan(t, "QA75 - QA76.95")

	// The very last book belongs three places to the left.
	report := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 76 .C66 2001",
		"QA 76.73 .G63 K47 2019",
		"QA 76.9 .A43 C67 2009",
		"QA 76.5 .B76 1994"),
		span)
	if counts(report)["order"] != 1 {
		t.Fatalf("the last book is out of place, got %+v", report.Findings)
	}
	finding := report.Findings[0]
	if finding.Position != 5 {
		t.Fatalf("the misfile is reported at position %d, want 5", finding.Position)
	}
	for _, want := range []string{"QA 76.5 .B76 1994", "QA 76.9 .A43 .C67 2009", "shelves before"} {
		if !strings.Contains(finding.Message, want) {
			t.Fatalf("the message %q says nothing about %q", finding.Message, want)
		}
	}
	if report.Clean() || report.Verdict() != Misfile {
		t.Fatalf("the shelf does not read in order: %+v", report)
	}

	// A shelf of two books with the second one wrong is the smallest case.
	pair := Read(items(t, "QA 76.9 .A43 C67 2009", "QA 76 .C66 2001"), span)
	if counts(pair)["order"] != 1 || pair.Findings[0].Position != 2 {
		t.Fatalf("a pair in the wrong order gave %+v", pair.Findings)
	}

	// Every descent along the shelf is reported, wherever it falls.
	long := Read(items(t,
		"QA 75 .A11 1990",
		"QA 76.9 .A43 C67 2009",
		"QA 76 .C66 2001",
		"QA 76.95 .D45 2011",
		"QA 76.5 .B76 1994"),
		span)
	if counts(long)["order"] != 2 {
		t.Fatalf("this shelf descends twice, got %+v", long.Findings)
	}
	at := []int{}
	for _, f := range long.Findings {
		if f.Rule == "order" {
			at = append(at, f.Position)
		}
	}
	if len(at) != 2 || at[0] != 3 || at[1] != 5 {
		t.Fatalf("the misfiles are at %v, want 3 and 5", at)
	}

	// A shelf that reads in order right to the end reports nothing.
	tidy := Read(items(t,
		"QA 75.5 .A44 1998",
		"QA 76 .C66 2001",
		"QA 76.73 .G63 K47 2019",
		"QA 76.9 .A43 C67 2009"),
		span)
	if !tidy.Clean() {
		t.Fatalf("this shelf reads in order, got %+v", tidy.Findings)
	}

	// One book on a shelf is always in order.
	single := Read(items(t, "QA 76 .C66 2001"), span)
	if !single.Clean() {
		t.Fatalf("one book cannot be out of order, got %+v", single.Findings)
	}

	// The listing marks the same places the reader reports.
	listing := Listing(items(t,
		"QA 75.5 .A44 1998",
		"QA 76.9 .A43 C67 2009",
		"QA 76.5 .B76 1994"))
	lines := strings.Split(strings.TrimRight(listing, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("the listing has %d lines:\n%s", len(lines), listing)
	}
	if !strings.Contains(lines[3], "out of order") {
		t.Fatalf("the last book is out of order:\n%s", listing)
	}
}
