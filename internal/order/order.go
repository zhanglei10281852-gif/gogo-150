// Package order puts call numbers into shelf order.
//
// Shelf order is not alphabetical order. The class letters are read as letters,
// the class number as a number, and the digits of a cutter as a decimal
// fraction. That last rule is the one that catches everybody: .G63 stands for
// G and 0.63, so it shelves before .G7, which stands for G and 0.7, even though
// 63 is the larger number.
package order

import (
	"fmt"
	"sort"
	"strings"

	"shelfmark/internal/mark"
)

// compareFraction compares two digit strings as decimal fractions, so 63 stands
// for 0.63 and 7 for 0.7, and 63 therefore comes first.
func compareFraction(first, second string) int {
	for i := 0; i < len(first) || i < len(second); i++ {
		left, right := byte('0'), byte('0')
		if i < len(first) {
			left = first[i]
		}
		if i < len(second) {
			right = second[i]
		}
		if left != right {
			if left < right {
				return -1
			}
			return 1
		}
	}
	return 0
}

// compareCutter puts one cutter before another.
func compareCutter(first, second mark.Cutter) int {
	if first.Letter != second.Letter {
		if first.Letter < second.Letter {
			return -1
		}
		return 1
	}
	return compareFraction(first.Digits, second.Digits)
}

// Compare reports whether a shelves before, with, or after b.
func Compare(a, b mark.Mark) int {
	if a.Class != b.Class {
		if a.Class < b.Class {
			return -1
		}
		return 1
	}
	if av, bv := a.Value(), b.Value(); av != bv {
		if av < bv {
			return -1
		}
		return 1
	}
	for i := 0; i < len(a.Cutters) && i < len(b.Cutters); i++ {
		if got := compareCutter(a.Cutters[i], b.Cutters[i]); got != 0 {
			return got
		}
	}
	if len(a.Cutters) != len(b.Cutters) {
		if len(a.Cutters) < len(b.Cutters) {
			return -1
		}
		return 1
	}
	if a.Date != b.Date {
		if a.Date < b.Date {
			return -1
		}
		return 1
	}
	first, second := strings.Join(a.Works, " "), strings.Join(b.Works, " ")
	if first != second {
		if first < second {
			return -1
		}
		return 1
	}
	return 0
}

// CompareBound compares a call number with a range bound, reading the bound only
// as far as it is written. A shelf labelled up to QA76.95 holds everything that
// starts QA76.95, whatever cutter or year follows, so a bound with no cutter says
// nothing about cutters.
func CompareBound(m, bound mark.Mark) int {
	if m.Class != bound.Class {
		if m.Class < bound.Class {
			return -1
		}
		return 1
	}
	if mv, bv := m.Value(), bound.Value(); mv != bv {
		if mv < bv {
			return -1
		}
		return 1
	}
	for i := range bound.Cutters {
		if i >= len(m.Cutters) {
			return -1
		}
		if got := compareCutter(m.Cutters[i], bound.Cutters[i]); got != 0 {
			return got
		}
	}
	if bound.Date > 0 && m.Date != bound.Date {
		if m.Date < bound.Date {
			return -1
		}
		return 1
	}
	if len(bound.Works) > 0 {
		first, second := strings.Join(m.Works, " "), strings.Join(bound.Works, " ")
		if first != second {
			if first < second {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Before reports whether a shelves before b.
func Before(a, b mark.Mark) bool { return Compare(a, b) < 0 }

// Equal reports whether two call numbers shelve in the same place.
func Equal(a, b mark.Mark) bool { return Compare(a, b) == 0 }

// Key builds a string that sorts the same way Compare orders, for feeding a
// database index or a sort utility that only knows about bytes.
func Key(m mark.Mark) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-3s", m.Class)
	fmt.Fprintf(&b, "%09.4f", m.Value())
	for i := 0; i < mark.MaxCutters; i++ {
		if i < len(m.Cutters) {
			fmt.Fprintf(&b, "|%s%s", m.Cutters[i].Letter, pad(m.Cutters[i].Digits))
			continue
		}
		b.WriteString("|      ")
	}
	fmt.Fprintf(&b, "|%04d", m.Date)
	fmt.Fprintf(&b, "|%s", strings.Join(m.Works, " "))
	return b.String()
}

// pad right fills a cutter's digits so that byte order matches fraction order.
func pad(digits string) string {
	const width = 6
	if len(digits) >= width {
		return digits[:width]
	}
	return digits + strings.Repeat("0", width-len(digits))
}

// Sort puts a list of call numbers into shelf order in place.
func Sort(marks []mark.Mark) {
	sort.SliceStable(marks, func(i, j int) bool { return Compare(marks[i], marks[j]) < 0 })
}

// Sorted returns a list in shelf order, leaving the one it was given alone.
func Sorted(marks []mark.Mark) []mark.Mark {
	out := make([]mark.Mark, len(marks))
	copy(out, marks)
	Sort(out)
	return out
}

// IsSorted reports whether a list is already in shelf order.
func IsSorted(marks []mark.Mark) bool {
	for i := 1; i < len(marks); i++ {
		if Compare(marks[i-1], marks[i]) > 0 {
			return false
		}
	}
	return true
}
