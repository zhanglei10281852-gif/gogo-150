package mark

import (
	"strings"
	"testing"
)

func TestParseSpacingDoesNotMatter(t *testing.T) {
	// The same call number turns up written several ways.
	for _, text := range []string{
		"QA76.73 .G63 K47 2019",
		"QA 76.73 .G63 .K47 2019",
		"QA76.73.G63.K47 2019",
		"qa 76.73 .g63 k47 2019",
		"  QA   76.73   .G63   K47   2019  ",
	} {
		m, err := Parse(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if m.Class != "QA" || m.Number != "76.73" || m.Date != 2019 {
			t.Fatalf("%q read as %+v", text, m)
		}
		if len(m.Cutters) != 2 {
			t.Fatalf("%q has %d cutters", text, len(m.Cutters))
		}
		if m.Cutters[0].Letter != "G" || m.Cutters[0].Digits != "63" {
			t.Fatalf("%q first cutter is %+v", text, m.Cutters[0])
		}
		if m.Cutters[1].Bare() != "K47" {
			t.Fatalf("%q second cutter is %s", text, m.Cutters[1].Bare())
		}
		if got := m.String(); got != "QA 76.73 .G63 .K47 2019" {
			t.Fatalf("%q prints back as %q", text, got)
		}
	}
}

func TestParseParts(t *testing.T) {
	m, err := Parse("HD9502.5 .G4 M37 1990 c.2")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Class != "HD" || m.Number != "9502.5" {
		t.Fatalf("class and number are %s %s", m.Class, m.Number)
	}
	if m.Value() != 9502.5 {
		t.Fatalf("the class number reads as %g", m.Value())
	}
	if len(m.Works) != 1 || m.Works[0] != "c.2" {
		t.Fatalf("the work marks are %v", m.Works)
	}
	if got := m.Compact(); got != "HD9502.5.G4.M371990c.2" {
		t.Fatalf("compact is %q", got)
	}
	if got := m.Lines(); len(got) != 6 {
		t.Fatalf("the label breaks into %v", got)
	}

	// A call number can be as short as letters and a number.
	short, err := Parse("Z675")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if short.Class != "Z" || short.Number != "675" || len(short.Cutters) != 0 || short.Date != 0 {
		t.Fatalf("Z675 read as %+v", short)
	}
	if got := short.String(); got != "Z 675" {
		t.Fatalf("Z675 prints as %q", got)
	}

	// One cutter and no year is the common shape for older stock.
	one, err := Parse("PN1993.5 .I88")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(one.Cutters) != 1 || one.Cutters[0].Bare() != "I88" || one.Date != 0 {
		t.Fatalf("PN1993.5 .I88 read as %+v", one)
	}
}

func TestCutterFraction(t *testing.T) {
	for digits, want := range map[string]float64{"6": 0.6, "63": 0.63, "638": 0.638, "7": 0.7, "75": 0.75} {
		c := Cutter{Letter: "G", Digits: digits}
		if got := c.Fraction(); got != want {
			t.Fatalf("G%s reads as %g, want %g", digits, got, want)
		}
	}
	if got := (Cutter{Letter: "G"}).Fraction(); got != 0 {
		t.Fatalf("a cutter with no digits reads as %g", got)
	}
	if got := (Cutter{Letter: "G", Digits: "63"}).String(); got != ".G63" {
		t.Fatalf("the cutter prints as %q", got)
	}
}

func TestIsWorkMark(t *testing.T) {
	for _, good := range []string{"v.2", "V.12", "pt.3", "no.4", "c.2", "ser.5", "bd.1", "Suppl.", "index", "Atlas", "plates"} {
		if !IsWorkMark(good) {
			t.Fatalf("%q is a work mark", good)
		}
	}
	for _, bad := range []string{"v.", "v.a", "zzz", "2019", "vol2", "", "c.2a"} {
		if IsWorkMark(bad) {
			t.Fatalf("%q is not a work mark", bad)
		}
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"empty", "   ", "cannot be empty"},
		{"no letters", "76.73 .G63", "starts with class letters"},
		{"too many letters", "QABC 76", "class letters"},
		{"no number", "QA .G63", "no class number"},
		{"number zero", "QA0", "outside 1 to"},
		{"number too big", "QA10000", "outside 1 to"},
		{"cutter with no digits", "QA76 .G", "no digits"},
		{"three cutters", "QA76 .G63 .K47 .M12", "at most 2 cutters"},
		{"junk on the end", "QA76 .C66 2001 oops", "not a cutter, a year or a work mark"},
		{"junk after two cutters", "QA76 .C66 D12 oops", "not a cutter, a year or a work mark"},
		{"junk where a cutter goes", "QA76 .C66 oops", "not a cutter letter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.text)
			if err == nil {
				t.Fatalf("%q should not parse", tc.text)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%q gave %q, want something about %q", tc.text, err, tc.want)
			}
			typed, ok := err.(*Error)
			if !ok {
				t.Fatalf("the error is a %T", err)
			}
			if typed.Raw == "" && tc.name != "empty" {
				t.Fatalf("the error does not carry the call number: %+v", typed)
			}
		})
	}
}

func TestDatesAndCutterOrder(t *testing.T) {
	// A four digit number after the cutters is a year, not a cutter.
	m, err := Parse("QA76 .C66 2001")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Date != 2001 || len(m.Cutters) != 1 {
		t.Fatalf("read as %+v", m)
	}
	// A number outside the plausible years is not a year.
	if _, err := Parse("QA76 .C66 12345"); err == nil {
		t.Fatal("12345 is not a year")
	}
	// A second year is not a second year.
	if _, err := Parse("QA76 .C66 2001 2002"); err == nil {
		t.Fatal("a call number carries one year")
	}
}

func TestMustParse(t *testing.T) {
	if got := MustParse("QA76").String(); got != "QA 76" {
		t.Fatalf("MustParse gave %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("MustParse should panic on nonsense")
		}
	}()
	MustParse("nonsense")
}
