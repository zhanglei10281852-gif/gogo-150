// Package mark reads Library of Congress call numbers.
//
// A call number is written the way it appears on a spine label:
//
//	QA 76.73 .G63 K47 2019 v.2
//	PS3566.Y55 A6 2004
//	HD9502.5 .G4 M37 1990 c.2
//
// It is a class letter group, a class number that may carry a decimal, up to two
// cutter numbers, an optional year, and then work marks such as v.2 or c.3. The
// spacing and the leading dots are decoration: the same call number turns up
// written half a dozen ways, so everything is read into one shape and printed
// back out in one shape.
package mark

import (
	"fmt"
	"strconv"
	"strings"
)

// Limits on what a call number may hold.
const (
	// MaxClassLetters is how many letters a class group may have.
	MaxClassLetters = 3
	// MaxCutters is how many cutter numbers a call number may carry.
	MaxCutters = 2
	// MaxClassNumber is the largest class number in the schedules.
	MaxClassNumber = 9999
	// EarliestDate and LatestDate bound what is read as a year.
	EarliestDate = 1000
	LatestDate   = 2999
)

// Cutter is one cutter number: a letter and the digits that follow it. The digits
// are read as a decimal fraction, so G63 is G and 0.63, which shelves before G7.
type Cutter struct {
	Letter string
	Digits string
}

// String prints the cutter the way it is written on a label.
func (c Cutter) String() string { return "." + c.Letter + c.Digits }

// Bare prints the cutter without its leading dot.
func (c Cutter) Bare() string { return c.Letter + c.Digits }

// Fraction is the decimal value the digits stand for.
func (c Cutter) Fraction() float64 {
	if c.Digits == "" {
		return 0
	}
	value, err := strconv.ParseFloat("0."+c.Digits, 64)
	if err != nil {
		return 0
	}
	return value
}

// Mark is one call number.
type Mark struct {
	Class   string
	Number  string
	Cutters []Cutter
	Date    int
	Works   []string
	Raw     string
}

// Value is the class number as a number, so 76.73 sorts between 76.7 and 76.9.
func (m Mark) Value() float64 {
	value, err := strconv.ParseFloat(m.Number, 64)
	if err != nil {
		return 0
	}
	return value
}

// String prints the call number in one shape, spaced the way a shelf list is.
func (m Mark) String() string {
	parts := []string{m.Class, m.Number}
	for _, c := range m.Cutters {
		parts = append(parts, c.String())
	}
	if m.Date > 0 {
		parts = append(parts, strconv.Itoa(m.Date))
	}
	parts = append(parts, m.Works...)
	return strings.Join(parts, " ")
}

// Compact prints the call number with nothing between its parts, which is how a
// barcode label carries it.
func (m Mark) Compact() string {
	out := m.Class + m.Number
	for _, c := range m.Cutters {
		out += c.String()
	}
	if m.Date > 0 {
		out += strconv.Itoa(m.Date)
	}
	for _, w := range m.Works {
		out += w
	}
	return out
}

// Lines breaks the call number into the pieces a spine label is stacked from.
func (m Mark) Lines() []string {
	out := []string{m.Class, m.Number}
	for _, c := range m.Cutters {
		out = append(out, c.String())
	}
	if m.Date > 0 {
		out = append(out, strconv.Itoa(m.Date))
	}
	if len(m.Works) > 0 {
		out = append(out, strings.Join(m.Works, " "))
	}
	return out
}

// Error is a parse error that says where in the call number it gave up.
type Error struct {
	Text string
	At   int
	Raw  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s at position %d of %q", e.Text, e.At, e.Raw)
}

// workMarks are the shapes a work mark may take. Anything else at the end of a
// call number is a typo, not a work mark.
var workPrefixes = []string{"v.", "pt.", "no.", "c.", "ser.", "bd."}

var workWords = []string{"suppl.", "index", "atlas", "plates"}

// IsWorkMark reports whether a token is a work mark such as v.2 or Suppl.
func IsWorkMark(token string) bool {
	lower := strings.ToLower(token)
	for _, word := range workWords {
		if lower == word {
			return true
		}
	}
	for _, prefix := range workPrefixes {
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		rest := token[len(prefix):]
		if rest == "" {
			return false
		}
		for i := 0; i < len(rest); i++ {
			if rest[i] < '0' || rest[i] > '9' {
				return false
			}
		}
		return true
	}
	return false
}

type scanner struct {
	raw string
	at  int
}

func (s *scanner) fail(format string, args ...any) error {
	return &Error{Text: fmt.Sprintf(format, args...), At: s.at, Raw: s.raw}
}

func (s *scanner) skipSpace() {
	for s.at < len(s.raw) && (s.raw[s.at] == ' ' || s.raw[s.at] == '\t') {
		s.at++
	}
}

func (s *scanner) done() bool {
	s.skipSpace()
	return s.at >= len(s.raw)
}

func (s *scanner) peek() byte {
	if s.at >= len(s.raw) {
		return 0
	}
	return s.raw[s.at]
}

func isLetter(b byte) bool { return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') }
func isDigit(b byte) bool  { return b >= '0' && b <= '9' }

// Parse reads a call number.
func Parse(text string) (Mark, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Mark{}, &Error{Text: "a call number cannot be empty", At: 0, Raw: text}
	}
	s := &scanner{raw: trimmed}
	out := Mark{Raw: trimmed}

	// The class letter group.
	s.skipSpace()
	start := s.at
	for s.at < len(s.raw) && isLetter(s.raw[s.at]) {
		s.at++
	}
	out.Class = strings.ToUpper(s.raw[start:s.at])
	if out.Class == "" {
		return Mark{}, s.fail("a call number starts with class letters")
	}
	if len(out.Class) > MaxClassLetters {
		return Mark{}, s.fail("%q is %d class letters, the schedules go up to %d",
			out.Class, len(out.Class), MaxClassLetters)
	}

	// The class number, with an optional decimal part.
	s.skipSpace()
	start = s.at
	for s.at < len(s.raw) && isDigit(s.raw[s.at]) {
		s.at++
	}
	whole := s.raw[start:s.at]
	if whole == "" {
		return Mark{}, s.fail("class %s has no class number", out.Class)
	}
	number := whole
	if s.peek() == '.' && s.at+1 < len(s.raw) && isDigit(s.raw[s.at+1]) {
		s.at++
		start = s.at
		for s.at < len(s.raw) && isDigit(s.raw[s.at]) {
			s.at++
		}
		number += "." + s.raw[start:s.at]
	}
	out.Number = number
	value, err := strconv.Atoi(whole)
	if err != nil {
		return Mark{}, s.fail("%q is not a class number", whole)
	}
	if value < 1 || value > MaxClassNumber {
		return Mark{}, s.fail("class number %s is outside 1 to %d", whole, MaxClassNumber)
	}

	// Cutters, an optional date and work marks, in that order.
	for !s.done() {
		if s.peek() == '.' && s.at+1 < len(s.raw) && isLetter(s.raw[s.at+1]) {
			s.at++
			cutter, err := s.cutter()
			if err != nil {
				return Mark{}, err
			}
			if len(out.Cutters) == MaxCutters {
				return Mark{}, s.fail("a call number carries at most %d cutters", MaxCutters)
			}
			out.Cutters = append(out.Cutters, cutter)
			continue
		}
		if isLetter(s.peek()) && len(out.Cutters) > 0 && len(out.Cutters) < MaxCutters && out.Date == 0 {
			cutter, err := s.cutter()
			if err != nil {
				return Mark{}, err
			}
			out.Cutters = append(out.Cutters, cutter)
			continue
		}
		token := s.token()
		if year, err := strconv.Atoi(token); err == nil &&
			year >= EarliestDate && year <= LatestDate && out.Date == 0 && len(token) == 4 {
			out.Date = year
			continue
		}
		if IsWorkMark(token) {
			out.Works = append(out.Works, token)
			continue
		}
		return Mark{}, s.fail("%q is not a cutter, a year or a work mark", token)
	}
	return out, nil
}

func (s *scanner) cutter() (Cutter, error) {
	start := s.at
	for s.at < len(s.raw) && isLetter(s.raw[s.at]) {
		s.at++
	}
	letter := strings.ToUpper(s.raw[start:s.at])
	if len(letter) != 1 {
		return Cutter{}, s.fail("%q is not a cutter letter", letter)
	}
	start = s.at
	for s.at < len(s.raw) && isDigit(s.raw[s.at]) {
		s.at++
	}
	digits := s.raw[start:s.at]
	if digits == "" {
		return Cutter{}, s.fail("cutter %s has no digits", letter)
	}
	return Cutter{Letter: letter, Digits: digits}, nil
}

func (s *scanner) token() string {
	s.skipSpace()
	start := s.at
	for s.at < len(s.raw) && s.raw[s.at] != ' ' && s.raw[s.at] != '\t' {
		s.at++
	}
	return s.raw[start:s.at]
}

// MustParse reads a call number and panics if it cannot, for tables of known
// good call numbers.
func MustParse(text string) Mark {
	m, err := Parse(text)
	if err != nil {
		panic(err)
	}
	return m
}
