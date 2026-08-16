package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestUsage(t *testing.T) {
	code, _, errOut := run()
	if code != ExitFailed || !strings.Contains(errOut, "usage: shelfmark") {
		t.Fatalf("no command exits %d with %q", code, errOut)
	}
	code, out, _ := run("help")
	if code != ExitOK || !strings.Contains(out, "exit codes") {
		t.Fatalf("help exits %d and prints %q", code, out)
	}
	for _, flag := range []string{"-h", "--help"} {
		if code, _, _ := run(flag); code != ExitOK {
			t.Fatalf("%s exits %d", flag, code)
		}
	}
	code, _, errOut = run("shelve")
	if code != ExitFailed || !strings.Contains(errOut, "is not a command") {
		t.Fatalf("an unknown command exits %d with %q", code, errOut)
	}
	if code, _, _ := run("read", "-nonsense"); code != ExitFailed {
		t.Fatalf("an unknown flag exits %d", code)
	}
}

func TestShelvesAndClasses(t *testing.T) {
	code, out, _ := run("shelves")
	if code != ExitOK {
		t.Fatalf("shelves exits %d", code)
	}
	for _, built := range Builtins() {
		if !strings.Contains(out, built.Name) || !strings.Contains(out, built.About) {
			t.Fatalf("the list is missing %s:\n%s", built.Name, out)
		}
	}
	if len(Builtins()) < 5 {
		t.Fatalf("only %d example shelves ship with the tool", len(Builtins()))
	}
	if _, ok := Builtin("nope"); ok {
		t.Fatal("nope is not a built-in shelf")
	}

	code, out, _ = run("classes")
	if code != ExitOK || !strings.Contains(out, "QA  mathematics and computing") {
		t.Fatalf("classes exits %d and prints:\n%s", code, out)
	}
	if !strings.Contains(out, "entries") {
		t.Fatalf("classes does not count the schedules:\n%s", out)
	}
}

func TestEveryExampleLoadsOrIsRefused(t *testing.T) {
	// Every example either loads or is refused with a reason: the examples double
	// as the fixtures the shelf reader is exercised against.
	for _, built := range Builtins() {
		built := built
		t.Run(built.Name, func(t *testing.T) {
			code, out, errOut := run("list", "-shelf", built.Name)
			switch code {
			case ExitOK:
				if !strings.Contains(out, "call number") {
					t.Fatalf("%s loaded but printed %q", built.Name, out)
				}
			case ExitFailed:
				if !strings.HasPrefix(errOut, "shelfmark: ") {
					t.Fatalf("%s was refused with %q", built.Name, errOut)
				}
			default:
				t.Fatalf("%s exits %d", built.Name, code)
			}
			if code, source, _ := run("source", "-shelf", built.Name); code != ExitOK || source != built.Text {
				t.Fatalf("source of %s exits %d", built.Name, code)
			}
		})
	}
}

func TestParseCommand(t *testing.T) {
	code, out, _ := run("parse", "QA76.73 .G63 K47 2019 v.2")
	if code != ExitOK {
		t.Fatalf("parse exits %d", code)
	}
	for _, want := range []string{
		"QA 76.73 .G63 .K47 2019 v.2",
		"class      QA (QA, mathematics and computing)",
		"number     76.73 (76.73)",
		"cutter 1   .G63 (G and 0.63)",
		"cutter 2   .K47 (K and 0.47)",
		"date       2019",
		"work       v.2",
		"compact    QA76.73.G63.K472019v.2",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("parse does not print %q:\n%s", want, out)
		}
	}
	// A house class reads as not in the schedules.
	code, out, _ = run("parse", "XX101 .A1 2001")
	if code != ExitOK || !strings.Contains(out, "not in the schedules") {
		t.Fatalf("a house class exits %d and prints:\n%s", code, out)
	}
	code, _, errOut := run("parse")
	if code != ExitFailed || !strings.Contains(errOut, "needs a call number") {
		t.Fatalf("parse with nothing exits %d with %q", code, errOut)
	}
	code, _, errOut = run("parse", "nonsense")
	if code != ExitFailed || !strings.Contains(errOut, "class letters") {
		t.Fatalf("parse of nonsense exits %d with %q", code, errOut)
	}
}

func TestKeyAndCompare(t *testing.T) {
	code, out, _ := run("key", "QA76.73 .G63 K47 2019")
	if code != ExitOK || !strings.Contains(out, "QA ") {
		t.Fatalf("key exits %d and prints:\n%s", code, out)
	}

	code, out, _ = run("compare", "QA76.73 .G63", "QA76.73 .G7")
	if code != ExitOK || !strings.Contains(out, "shelves before") {
		t.Fatalf("compare exits %d and prints:\n%s", code, out)
	}
	code, out, _ = run("compare", "QA76.73 .G7", "QA76.73 .G63")
	if code != ExitOK || !strings.Contains(out, "shelves after") {
		t.Fatalf("compare exits %d and prints:\n%s", code, out)
	}
	code, out, _ = run("compare", "QA76 .C66 2001", "QA76.C66 2001")
	if code != ExitOK || !strings.Contains(out, "same place") {
		t.Fatalf("compare exits %d and prints:\n%s", code, out)
	}
	code, _, errOut := run("compare", "QA76")
	if code != ExitFailed || !strings.Contains(errOut, "two call numbers") {
		t.Fatalf("compare with one call number exits %d with %q", code, errOut)
	}
}

func TestSpanAndList(t *testing.T) {
	code, out, _ := run("span", "-shelf", "mathematics")
	if code != ExitOK {
		t.Fatalf("span exits %d:\n%s", code, out)
	}
	for _, want := range []string{"QA 75 - QA 76.95", "mathematics and computing", "6 inside, 0 outside"} {
		if !strings.Contains(out, want) {
			t.Fatalf("span does not print %q:\n%s", want, out)
		}
	}
	code, out, _ = run("span", "-shelf", "strays")
	if code != ExitFindings || !strings.Contains(out, "1 outside") {
		t.Fatalf("a shelf with a stray exits %d and prints:\n%s", code, out)
	}

	code, out, _ = run("list", "-shelf", "misfiled")
	if code != ExitOK || !strings.Contains(out, "out of order") {
		t.Fatalf("list exits %d and prints:\n%s", code, out)
	}
}

func TestSortCommand(t *testing.T) {
	code, out, _ := run("sort", "-shelf", "mathematics")
	if code != ExitOK || !strings.Contains(out, "already stands in this order") {
		t.Fatalf("sort exits %d and prints:\n%s", code, out)
	}
	code, out, _ = run("sort", "-shelf", "misfiled")
	if code != ExitFindings || !strings.Contains(out, "does not stand in this order") {
		t.Fatalf("sort exits %d and prints:\n%s", code, out)
	}
	// The sorted listing is in shelf order.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if !strings.Contains(lines[0], "QA 75.5") || !strings.Contains(lines[1], "QA 76 ") {
		t.Fatalf("the sorted listing starts:\n%s", out)
	}
}

func TestReadCommand(t *testing.T) {
	code, out, _ := run("read", "-shelf", "mathematics")
	if code != ExitOK || !strings.Contains(out, "reads in order") {
		t.Fatalf("a tidy shelf exits %d and prints:\n%s", code, out)
	}
	for _, tc := range []struct {
		shelf string
		rule  string
	}{
		{"misfiled", "order"},
		{"strays", "stray"},
		{"dupes", "duplicate"},
	} {
		code, out, _ := run("read", "-shelf", tc.shelf)
		if code != ExitFindings {
			t.Fatalf("%s should report something, exits %d:\n%s", tc.shelf, code, out)
		}
		if !strings.Contains(out, tc.rule) {
			t.Fatalf("%s should trip the %s rule:\n%s", tc.shelf, tc.rule, out)
		}
	}
}

func TestLabelCommand(t *testing.T) {
	code, out, _ := run("label", "-shelf", "dupes")
	if code != ExitOK {
		t.Fatalf("label exits %d:\n%s", code, out)
	}
	if !strings.Contains(out, "3 labels") {
		t.Fatalf("the sheet reads:\n%s", out)
	}
	if !strings.Contains(out, "|QA        |") {
		t.Fatalf("the labels do not draw:\n%s", out)
	}
	code, out, _ = run("label", "-shelf", "dupes", "-location", "REF,STORE")
	if code != ExitOK || !strings.Contains(out, "|REF       |") || !strings.Contains(out, "|STORE     |") {
		t.Fatalf("labels with a location exit %d and print:\n%s", code, out)
	}
	code, out, _ = run("label", "-shelf", "dupes", "-location", "SPECIAL COLLECTIONS")
	if code != ExitFindings || !strings.Contains(out, "do not fit") {
		t.Fatalf("an overlong location exits %d and prints:\n%s", code, out)
	}
}

func TestFileHandling(t *testing.T) {
	code, _, errOut := run("read", "-file", filepath.Join(t.TempDir(), "missing.shelf"))
	if code != ExitFailed || !strings.Contains(errOut, "cannot read") {
		t.Fatalf("a missing file exits %d with %q", code, errOut)
	}

	dir := t.TempDir()
	good := filepath.Join(dir, "good.shelf")
	body := "# a small bay\nSPAN Z675 - Z676\nZ675 .U5 A44 1996 | b1\nZ675 .U5 B12 2001 | b2\n"
	if err := os.WriteFile(good, []byte(body), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	code, out, _ := run("read", "-file", good)
	if code != ExitOK || !strings.Contains(out, "reads in order") {
		t.Fatalf("a good file exits %d and prints:\n%s", code, out)
	}

	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"no span", "Z675 .U5 A44 1996 | b1\n", "no SPAN line"},
		{"two spans", "SPAN Z675 - Z676\nSPAN Z677 - Z678\nZ675 .U5 A44 1996 | b1\n", "already has a range"},
		{"no items", "SPAN Z675 - Z676\n", "no items"},
		{"bad span", "SPAN nonsense\nZ675 .U5 A44 1996 | b1\n", "line 1"},
		{"bad item", "SPAN Z675 - Z676\nnonsense | b1\n", "line 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".shelf")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			code, _, errOut := run("read", "-file", path)
			if code != ExitFailed || !strings.Contains(errOut, tc.want) {
				t.Fatalf("%s exits %d with %q", tc.name, code, errOut)
			}
		})
	}

	code, _, errOut = run("read", "-shelf", "nope")
	if code != ExitFailed || !strings.Contains(errOut, "not a built-in shelf") {
		t.Fatalf("an unknown shelf exits %d with %q", code, errOut)
	}
}
