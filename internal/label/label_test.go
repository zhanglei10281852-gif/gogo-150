package label

import (
	"strings"
	"testing"

	"shelfmark/internal/mark"
)

func TestWrapOneLabel(t *testing.T) {
	printed := Wrap(mark.MustParse("QA76.73 .G63 K47 2019 v.2"))
	want := []string{"QA", "76.73", ".G63", ".K47", "2019", "v.2"}
	if len(printed.Lines) != len(want) {
		t.Fatalf("the label stacks into %v", printed.Lines)
	}
	for i, line := range want {
		if printed.Lines[i] != line {
			t.Fatalf("line %d is %q, want %q (whole label %v)", i, printed.Lines[i], line, printed.Lines)
		}
	}
	if printed.Height() != 6 {
		t.Fatalf("the label is %d lines tall", printed.Height())
	}
	if len(printed.Overflow()) != 0 {
		t.Fatalf("these lines do not fit: %v", printed.Overflow())
	}
	drawn := printed.Render()
	if !strings.Contains(drawn, "|QA        |") {
		t.Fatalf("the label draws as:\n%s", drawn)
	}
	if strings.Count(drawn, "+----------+") != 2 {
		t.Fatalf("the label has no box:\n%s", drawn)
	}
}

func TestLocationLinesGoOnEveryLabel(t *testing.T) {
	sheet := NewSheet("ref", " oversize ", "  ")
	if got := sheet.Location(); len(got) != 2 || got[0] != "REF" || got[1] != "OVERSIZE" {
		t.Fatalf("the location lines are %v", got)
	}
	first := sheet.Add(mark.MustParse("QA76 .C66 2001"))
	second := sheet.Add(mark.MustParse("QA76.73 .G63 K47 2019"))
	if first.Lines[0] != "REF" || second.Lines[0] != "REF" {
		t.Fatalf("the location is missing: %v and %v", first.Lines, second.Lines)
	}
	if got := strings.Join(first.Lines, "/"); got != "REF/OVERSIZE/QA/76/.C66/2001" {
		t.Fatalf("the first label is %q", got)
	}
	if got := strings.Join(second.Lines, "/"); got != "REF/OVERSIZE/QA/76.73/.G63/.K47/2019" {
		t.Fatalf("the second label is %q", got)
	}
	// The location list belongs to the caller.
	got := sheet.Location()
	got[0] = "changed"
	if sheet.Location()[0] != "REF" {
		t.Fatal("editing the listed location changed the sheet")
	}
}

func TestSheetPrintsEveryCallNumber(t *testing.T) {
	sheet := NewSheet("REF")
	texts := []string{
		"QA76 .C66 2001",
		"QA76.73 .G63 K47 2019 v.2",
		"Z675 .U5 A44 1996",
		"E184 .A1 M67 2003",
	}
	for i, text := range texts {
		m := mark.MustParse(text)
		printed := sheet.Add(m)
		wanted := append([]string{"REF"}, m.Lines()...)
		if strings.Join(printed.Lines, "/") != strings.Join(wanted, "/") {
			t.Fatalf("label %d for %s reads %v, want %v", i, text, printed.Lines, wanted)
		}
		if printed.Mark.String() != m.String() {
			t.Fatalf("label %d carries %s", i, printed.Mark)
		}
	}
	if sheet.Count() != len(texts) {
		t.Fatalf("the sheet printed %d labels", sheet.Count())
	}
	if len(sheet.Labels()) != len(texts) {
		t.Fatalf("the sheet lists %d labels", len(sheet.Labels()))
	}
}

func TestRenderAndFlat(t *testing.T) {
	sheet := NewSheet()
	sheet.Add(mark.MustParse("QA76 .C66 2001"))
	sheet.Add(mark.MustParse("Z675 .U5 A44 1996"))
	drawn := sheet.Render()
	if !strings.Contains(drawn, "2 labels, 9 lines") {
		t.Fatalf("the sheet reads:\n%s", drawn)
	}
	flat := sheet.Flat()
	lines := strings.Split(strings.TrimRight(flat, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("the flat sheet has %d lines:\n%s", len(lines), flat)
	}
	if !strings.Contains(lines[0], "QA/76/.C66/2001") {
		t.Fatalf("the first flat line is %q", lines[0])
	}
	if !strings.Contains(lines[1], "Z/675/.U5/.A44/1996") {
		t.Fatalf("the second flat line is %q", lines[1])
	}
}

func TestOverflow(t *testing.T) {
	sheet := NewSheet("SPECIAL COLLECTIONS")
	printed := sheet.Add(mark.MustParse("QA76 .C66 2001"))
	over := printed.Overflow()
	if len(over) != 1 || over[0] != "SPECIAL COLLECTIONS" {
		t.Fatalf("the overflowing lines are %v", over)
	}
	drawn := printed.Render()
	for _, line := range strings.Split(strings.TrimRight(drawn, "\n"), "\n") {
		if len(line) != Width+2 {
			t.Fatalf("the drawn line %q is %d wide, want %d", line, len(line), Width+2)
		}
	}
}
