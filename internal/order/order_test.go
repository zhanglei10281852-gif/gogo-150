package order

import (
	"strings"
	"testing"

	"shelfmark/internal/mark"
)

func marks(t *testing.T, texts ...string) []mark.Mark {
	t.Helper()
	out := make([]mark.Mark, 0, len(texts))
	for _, text := range texts {
		m, err := mark.Parse(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		out = append(out, m)
	}
	return out
}

func TestClassLettersThenNumber(t *testing.T) {
	// Letters first, then the class number read as a number rather than as text.
	ordered := marks(t, "E 184", "QA 9", "QA 76", "QA 76.5", "QA 100", "QA 101", "TK 5105", "Z 675")
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 {
			t.Fatalf("%s does not shelve before %s", ordered[i-1], ordered[i])
		}
	}
	if !IsSorted(ordered) {
		t.Fatal("the list should already be in shelf order")
	}
	// A shorter letter group shelves before a longer one that starts the same way.
	pair := marks(t, "Q 175", "QA 9")
	if Compare(pair[0], pair[1]) >= 0 {
		t.Fatalf("%s should shelve before %s", pair[0], pair[1])
	}
}

func TestDecimalClassNumbers(t *testing.T) {
	// 76.9 is larger than 76.73, whatever the digits look like side by side.
	ordered := marks(t, "QA 76.7", "QA 76.73", "QA 76.75", "QA 76.9", "QA 76.95", "QA 77")
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 {
			t.Fatalf("%s does not shelve before %s", ordered[i-1], ordered[i])
		}
	}
}

func TestCutterDigitsAreDecimals(t *testing.T) {
	// G63 is G and 0.63, so it shelves before G7, which is G and 0.7.
	ordered := marks(t,
		"QA 76.73 .G5", "QA 76.73 .G6", "QA 76.73 .G63", "QA 76.73 .G638",
		"QA 76.73 .G64", "QA 76.73 .G7", "QA 76.73 .G75", "QA 76.73 .H1")
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 {
			t.Fatalf("%s does not shelve before %s", ordered[i-1], ordered[i])
		}
	}
	// The same rule applies to the second cutter.
	second := marks(t, "QA 76.73 .G63 A63", "QA 76.73 .G63 A7")
	if Compare(second[0], second[1]) >= 0 {
		t.Fatalf("%s should shelve before %s", second[0], second[1])
	}
	// A call number with fewer cutters shelves before one that adds another.
	fewer := marks(t, "QA 76.73 .G63", "QA 76.73 .G63 A11")
	if Compare(fewer[0], fewer[1]) >= 0 {
		t.Fatalf("%s should shelve before %s", fewer[0], fewer[1])
	}
}

func TestDatesAndWorkMarks(t *testing.T) {
	ordered := marks(t,
		"QA 76.73 .G63 K47",
		"QA 76.73 .G63 K47 2015",
		"QA 76.73 .G63 K47 2019",
		"QA 76.73 .G63 K47 2019 c.2",
		"QA 76.73 .G63 K47 2019 v.2")
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 {
			t.Fatalf("%s does not shelve before %s", ordered[i-1], ordered[i])
		}
	}
	same := marks(t, "QA 76 .C66 2001", "QA 76 .C66 2001")
	if !Equal(same[0], same[1]) || Compare(same[0], same[1]) != 0 {
		t.Fatal("two copies of one call number shelve in the same place")
	}
	if Before(same[0], same[1]) {
		t.Fatal("neither copy shelves before the other")
	}
}

func TestSortLeavesTheInputAlone(t *testing.T) {
	given := marks(t, "QA 76.9", "QA 75.5", "QA 76.73 .G7", "QA 76.73 .G63")
	sorted := Sorted(given)
	want := []string{"QA 75.5", "QA 76.73 .G63", "QA 76.73 .G7", "QA 76.9"}
	for i, text := range want {
		if sorted[i].String() != text {
			t.Fatalf("position %d is %s, want %s (whole list %v)", i, sorted[i], text, texts(sorted))
		}
	}
	if given[0].String() != "QA 76.9" {
		t.Fatalf("Sorted disturbed the list it was given: %v", texts(given))
	}
	if IsSorted(given) {
		t.Fatal("the list it was given is not in shelf order")
	}
	Sort(given)
	if !IsSorted(given) {
		t.Fatalf("Sort left %v", texts(given))
	}
}

func TestKeySortsTheSameWay(t *testing.T) {
	ordered := marks(t,
		"E 184", "QA 9", "QA 76", "QA 76.5", "QA 76.73 .G6", "QA 76.73 .G63",
		"QA 76.73 .G63 A11", "QA 76.73 .G7", "QA 76.9", "QA 100", "TK 5105", "Z 675")
	for i := 1; i < len(ordered); i++ {
		before, after := Key(ordered[i-1]), Key(ordered[i])
		if before >= after {
			t.Fatalf("the key of %s (%q) does not sort before the key of %s (%q)",
				ordered[i-1], before, ordered[i], after)
		}
	}
	// Equal call numbers key the same.
	same := marks(t, "QA 76 .C66 2001", "QA76.C66 2001")
	if Key(same[0]) != Key(same[1]) {
		t.Fatalf("%q and %q key differently", Key(same[0]), Key(same[1]))
	}
	if strings.Contains(Key(same[0]), "\n") {
		t.Fatal("a key should be one line")
	}
}

func TestCompareBoundReadsTheBoundAsFarAsItIsWritten(t *testing.T) {
	bound := marks(t, "QA 76.95")[0]
	for _, text := range []string{"QA 76.95", "QA 76.95 .D45", "QA 76.95 .D45 2011", "QA 76.95 .Z99 2099 v.9"} {
		m := marks(t, text)[0]
		if got := CompareBound(m, bound); got != 0 {
			t.Fatalf("%s against the bound %s gave %d, want 0", m, bound, got)
		}
	}
	for _, text := range []string{"QA 76.96", "QA 77", "TK 1"} {
		m := marks(t, text)[0]
		if got := CompareBound(m, bound); got != 1 {
			t.Fatalf("%s against the bound %s gave %d, want 1", m, bound, got)
		}
	}
	for _, text := range []string{"QA 76.9", "QA 76", "E 184"} {
		m := marks(t, text)[0]
		if got := CompareBound(m, bound); got != -1 {
			t.Fatalf("%s against the bound %s gave %d, want -1", m, bound, got)
		}
	}
	// A bound written down to its cutter does read the cutter.
	tight := marks(t, "QA 76.73 .G63")[0]
	if got := CompareBound(marks(t, "QA 76.73 .G7")[0], tight); got != 1 {
		t.Fatalf(".G7 against the bound .G63 gave %d", got)
	}
	if got := CompareBound(marks(t, "QA 76.73")[0], tight); got != -1 {
		t.Fatalf("a call number with no cutter against a cutter bound gave %d", got)
	}
}

func texts(marks []mark.Mark) []string {
	out := make([]string, len(marks))
	for i, m := range marks {
		out[i] = m.String()
	}
	return out
}
