package span

import (
	"strings"
	"testing"

	"shelfmark/internal/mark"
)

func TestParse(t *testing.T) {
	s, err := Parse("QA75 - QA76.95")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.From.String() != "QA 75" || s.To.String() != "QA 76.95" || s.Open {
		t.Fatalf("the range read as %+v", s)
	}
	if got := s.String(); got != "QA 75 - QA 76.95" {
		t.Fatalf("the range prints as %q", got)
	}
	if s.Class() != "QA" {
		t.Fatalf("the range starts in class %s", s.Class())
	}

	open, err := Parse("Z 675 -")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !open.Open {
		t.Fatalf("Z 675 - has no upper bound: %+v", open)
	}
	if got := open.String(); got != "Z 675 -" {
		t.Fatalf("an open range prints as %q", got)
	}

	for _, tc := range []struct {
		name string
		text string
		want string
	}{
		{"empty", "  ", "cannot be empty"},
		{"no dash", "QA75 QA76", "needs a dash"},
		{"bad start", "?? - QA76", "the start of the range"},
		{"bad end", "QA75 - ??", "the end of the range"},
		{"backwards", "QA76.95 - QA75", "runs backwards"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse(tc.text); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%q gave %v", tc.text, err)
			}
		})
	}
}

func TestContains(t *testing.T) {
	s, err := Parse("QA75 - QA76.95")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, text := range []string{
		"QA 75", "QA 75.5 .A44 1998", "QA 76", "QA 76.73 .G63 K47 2019",
		"QA 76.9", "QA 76.95", "QA 76.95 .D45 2011",
	} {
		if !s.Contains(mark.MustParse(text)) {
			t.Fatalf("%s belongs on %s", text, s)
		}
	}
	for _, text := range []string{"QA 74.9", "QA 76.96", "QA 77", "TK 5105", "E 184"} {
		if s.Contains(mark.MustParse(text)) {
			t.Fatalf("%s does not belong on %s", text, s)
		}
	}

	open, _ := Parse("Z 675 -")
	if !open.Contains(mark.MustParse("ZA 3088")) || !open.Contains(mark.MustParse("Z 9999")) {
		t.Fatal("an open range runs on to the end of the collection")
	}
	if open.Contains(mark.MustParse("Z 674")) {
		t.Fatal("an open range still has a lower bound")
	}
}

func TestOverlaps(t *testing.T) {
	a, _ := Parse("QA75 - QA76.95")
	b, _ := Parse("QA76 - QA77")
	c, _ := Parse("QA78 - QA79")
	open, _ := Parse("QA76 -")
	if !a.Overlaps(b) || !b.Overlaps(a) {
		t.Fatal("QA75-QA76.95 and QA76-QA77 share shelf space")
	}
	if a.Overlaps(c) || c.Overlaps(a) {
		t.Fatal("QA75-QA76.95 and QA78-QA79 do not")
	}
	if !open.Overlaps(c) || !c.Overlaps(open) {
		t.Fatal("an open range reaches QA78-QA79")
	}
	other, _ := Parse("QA70 -")
	if !open.Overlaps(other) {
		t.Fatal("two open ranges always share space")
	}
}

func TestSubject(t *testing.T) {
	s, _ := Parse("QA75 - QA76.95")
	if got := s.Subject(); got != "mathematics and computing" {
		t.Fatalf("QA reads as %q", got)
	}
	if got := s.Describe(); !strings.Contains(got, "QA: mathematics and computing") {
		t.Fatalf("Describe reads %q", got)
	}
	// A range whose exact letters are not listed falls back to the broader class.
	narrow, _ := Parse("PS3566 - PS3567")
	if got := narrow.Subject(); got != "American literature" {
		t.Fatalf("PS reads as %q", got)
	}
}
