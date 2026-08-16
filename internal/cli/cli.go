// Package cli is the command line front end of shelfmark, the call number tool.
//
// Commands that work on a single call number take it as an argument. Commands
// that work on a shelf take a built-in example with -shelf or a shelf list file
// with -file.
//
// Exit codes: 0 when the command ran and found nothing wrong, 1 when the input
// could not be read, and 2 when the command ran but the shelf reader found
// something.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"shelfmark/internal/label"
	"shelfmark/internal/mark"
	"shelfmark/internal/order"
	"shelfmark/internal/schedule"
	"shelfmark/internal/shelf"
	"shelfmark/internal/span"
)

// Exit codes.
const (
	// ExitOK means the command ran and found nothing wrong.
	ExitOK = 0
	// ExitFailed means the input could not be read.
	ExitFailed = 1
	// ExitFindings means the command ran but the shelf reader found something.
	ExitFindings = 2
)

type command struct {
	name  string
	about string
	run   func(*session) int
}

var commands = []command{
	{"shelves", "list the example shelf lists", runShelves},
	{"classes", "list the class letters and what they stand for", runClasses},
	{"parse", "read a call number and print it back in one shape", runParse},
	{"key", "print the sort key a call number indexes under", runKey},
	{"compare", "put two call numbers in shelf order", runCompare},
	{"source", "print a shelf list as written", runSource},
	{"span", "describe the range a shelf is labelled with", runSpan},
	{"list", "print a shelf as it stands", runList},
	{"sort", "print a shelf in shelf order", runSort},
	{"label", "print spine labels for a shelf", runLabel},
	{"read", "read a shelf and report what is wrong", runRead},
}

type session struct {
	out      io.Writer
	err      io.Writer
	args     []string
	location string
	name     string
	text     string

	shelfSpan span.Span
	items     []shelf.Item
}

// Run executes one command and returns the process exit code.
func Run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		usage(errOut)
		return ExitFailed
	}
	name := args[0]
	if name == "-h" || name == "--help" || name == "help" {
		usage(out)
		return ExitOK
	}
	var chosen *command
	for i := range commands {
		if commands[i].name == name {
			chosen = &commands[i]
			break
		}
	}
	if chosen == nil {
		fmt.Fprintf(errOut, "shelfmark: %q is not a command\n", name)
		usage(errOut)
		return ExitFailed
	}

	set := flag.NewFlagSet("shelfmark "+name, flag.ContinueOnError)
	set.SetOutput(errOut)
	which := set.String("shelf", "mathematics", "name of a built-in shelf list")
	file := set.String("file", "", "path to a shelf list")
	location := set.String("location", "", "location lines to print on every label")
	if err := set.Parse(args[1:]); err != nil {
		return ExitFailed
	}

	s := &session{out: out, err: errOut, args: set.Args(), location: *location}
	switch chosen.name {
	case "shelves", "classes", "parse", "key", "compare":
	default:
		if err := s.read(*which, *file); err != nil {
			fmt.Fprintf(errOut, "shelfmark: %v\n", err)
			return ExitFailed
		}
		if chosen.name != "source" {
			if err := s.load(); err != nil {
				fmt.Fprintf(errOut, "shelfmark: %v\n", err)
				return ExitFailed
			}
		}
	}
	return chosen.run(s)
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "shelfmark reads Library of Congress call numbers and puts them in shelf order.\n\n")
	fmt.Fprintf(w, "usage: shelfmark <command> [call number ...] [-shelf name | -file path] [-location line]\n\n")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-8s %s\n", c.name, c.about)
	}
	fmt.Fprintf(w, "\nexit codes: 0 nothing wrong, 1 could not read the input, 2 the shelf reader found something\n")
}

func (s *session) read(which, file string) error {
	if file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("cannot read %s: %v", file, err)
		}
		s.name = file
		s.text = string(raw)
		return nil
	}
	built, ok := Builtin(which)
	if !ok {
		return fmt.Errorf("%q is not a built-in shelf, try shelfmark shelves", which)
	}
	s.name = built.Name
	s.text = built.Text
	return nil
}

// load reads a shelf list: a SPAN line and then one item per line, the call
// number and the barcode separated by a bar.
func (s *session) load() error {
	position := 0
	seenSpan := false
	for number, raw := range strings.Split(s.text, "\n") {
		line := raw
		if cut := strings.IndexByte(line, '#'); cut >= 0 {
			line = line[:cut]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if rest, ok := cutPrefix(line, "SPAN"); ok {
			if seenSpan {
				return fmt.Errorf("line %d: the shelf already has a range", number+1)
			}
			parsed, err := span.Parse(rest)
			if err != nil {
				return fmt.Errorf("line %d: %v", number+1, err)
			}
			s.shelfSpan = parsed
			seenSpan = true
			continue
		}
		text, barcode := line, ""
		if cut := strings.Index(line, "|"); cut >= 0 {
			text = strings.TrimSpace(line[:cut])
			barcode = strings.TrimSpace(line[cut+1:])
		}
		m, err := mark.Parse(text)
		if err != nil {
			return fmt.Errorf("line %d: %v", number+1, err)
		}
		position++
		s.items = append(s.items, shelf.Item{Position: position, Mark: m, Barcode: barcode})
	}
	if !seenSpan {
		return fmt.Errorf("the shelf list has no SPAN line")
	}
	if len(s.items) == 0 {
		return fmt.Errorf("the shelf list has no items")
	}
	return nil
}

func cutPrefix(line, word string) (string, bool) {
	if len(line) <= len(word) {
		return "", false
	}
	if !strings.EqualFold(line[:len(word)], word) {
		return "", false
	}
	if line[len(word)] != ' ' && line[len(word)] != '\t' {
		return "", false
	}
	return strings.TrimSpace(line[len(word):]), true
}

func (s *session) fail(err error) int {
	fmt.Fprintf(s.err, "shelfmark: %v\n", err)
	return ExitFailed
}

func (s *session) callNumber(at int) (mark.Mark, bool) {
	if at >= len(s.args) {
		return mark.Mark{}, false
	}
	m, err := mark.Parse(s.args[at])
	if err != nil {
		s.fail(err)
		return mark.Mark{}, false
	}
	return m, true
}

func runShelves(s *session) int {
	for _, built := range Builtins() {
		fmt.Fprintf(s.out, "%-12s %s\n", built.Name, built.About)
	}
	return ExitOK
}

func runClasses(s *session) int {
	for _, class := range schedule.All() {
		fmt.Fprintf(s.out, "%-3s %s\n", class.Letters, class.Subject)
	}
	fmt.Fprintf(s.out, "%d entries\n", schedule.Count())
	return ExitOK
}

func runParse(s *session) int {
	if len(s.args) == 0 {
		return s.fail(fmt.Errorf("parse needs a call number"))
	}
	for _, text := range s.args {
		m, err := mark.Parse(text)
		if err != nil {
			return s.fail(err)
		}
		subject := "not in the schedules"
		if class := schedule.Of(m.Class); class != nil {
			subject = fmt.Sprintf("%s, %s", class.Letters, class.Subject)
		}
		fmt.Fprintf(s.out, "%s\n", m)
		fmt.Fprintf(s.out, "  class      %s (%s)\n", m.Class, subject)
		fmt.Fprintf(s.out, "  number     %s (%g)\n", m.Number, m.Value())
		for i, c := range m.Cutters {
			fmt.Fprintf(s.out, "  cutter %d   %s (%s and %g)\n", i+1, c, c.Letter, c.Fraction())
		}
		if m.Date > 0 {
			fmt.Fprintf(s.out, "  date       %d\n", m.Date)
		}
		if len(m.Works) > 0 {
			fmt.Fprintf(s.out, "  work       %s\n", strings.Join(m.Works, " "))
		}
		fmt.Fprintf(s.out, "  compact    %s\n", m.Compact())
	}
	return ExitOK
}

func runKey(s *session) int {
	if len(s.args) == 0 {
		return s.fail(fmt.Errorf("key needs a call number"))
	}
	for _, text := range s.args {
		m, err := mark.Parse(text)
		if err != nil {
			return s.fail(err)
		}
		fmt.Fprintf(s.out, "%-30s %q\n", m, order.Key(m))
	}
	return ExitOK
}

func runCompare(s *session) int {
	if len(s.args) != 2 {
		return s.fail(fmt.Errorf("compare needs two call numbers"))
	}
	first, ok := s.callNumber(0)
	if !ok {
		return ExitFailed
	}
	second, ok := s.callNumber(1)
	if !ok {
		return ExitFailed
	}
	switch order.Compare(first, second) {
	case -1:
		fmt.Fprintf(s.out, "%s shelves before %s\n", first, second)
	case 1:
		fmt.Fprintf(s.out, "%s shelves after %s\n", first, second)
	default:
		fmt.Fprintf(s.out, "%s and %s shelve in the same place\n", first, second)
	}
	return ExitOK
}

func runSource(s *session) int {
	fmt.Fprint(s.out, s.text)
	return ExitOK
}

func runSpan(s *session) int {
	fmt.Fprintf(s.out, "%s\n", s.shelfSpan.Describe())
	fmt.Fprintf(s.out, "  from     %s\n", s.shelfSpan.From)
	if s.shelfSpan.Open {
		fmt.Fprintf(s.out, "  to       open ended\n")
	} else {
		fmt.Fprintf(s.out, "  to       %s\n", s.shelfSpan.To)
	}
	inside, outside := 0, 0
	for _, item := range s.items {
		if s.shelfSpan.Contains(item.Mark) {
			inside++
			continue
		}
		outside++
	}
	fmt.Fprintf(s.out, "  items    %d inside, %d outside\n", inside, outside)
	if outside > 0 {
		return ExitFindings
	}
	return ExitOK
}

func runList(s *session) int {
	fmt.Fprint(s.out, shelf.Listing(s.items))
	return ExitOK
}

func runSort(s *session) int {
	marks := order.Sorted(shelf.Marks(s.items))
	for i, m := range marks {
		fmt.Fprintf(s.out, "%3d %s\n", i+1, m)
	}
	if order.IsSorted(shelf.Marks(s.items)) {
		fmt.Fprintf(s.out, "the shelf already stands in this order\n")
		return ExitOK
	}
	fmt.Fprintf(s.out, "the shelf does not stand in this order\n")
	return ExitFindings
}

func runLabel(s *session) int {
	lines := []string{}
	if s.location != "" {
		lines = strings.Split(s.location, ",")
	}
	sheet := label.NewSheet(lines...)
	for _, item := range s.items {
		sheet.Add(item.Mark)
	}
	fmt.Fprint(s.out, sheet.Render())
	fmt.Fprint(s.out, sheet.Flat())
	over := 0
	for _, printed := range sheet.Labels() {
		over += len(printed.Overflow())
	}
	if over > 0 {
		fmt.Fprintf(s.out, "%d lines do not fit across a %d character label\n", over, label.Width)
		return ExitFindings
	}
	return ExitOK
}

func runRead(s *session) int {
	fmt.Fprintf(s.out, "shelf %s: %s\n", s.name, s.shelfSpan.Describe())
	report := shelf.Read(s.items, s.shelfSpan)
	fmt.Fprint(s.out, shelf.Render(report))
	if !report.Clean() {
		return ExitFindings
	}
	return ExitOK
}
