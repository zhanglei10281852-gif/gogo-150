// Package schedule holds the Library of Congress class letters and what they
// stand for, so a call number can be reported with a subject rather than just a
// pair of letters.
//
// Local collections use letter groups that are not in the schedules at all, so a
// lookup answers with nothing rather than guessing.
package schedule

import (
	"sort"
	"strings"
)

// Class is one entry of the schedules.
type Class struct {
	Letters string
	Subject string
}

var classes = map[string]string{
	"A":  "general works",
	"AE": "encyclopaedias",
	"B":  "philosophy and religion",
	"BF": "psychology",
	"C":  "auxiliary sciences of history",
	"D":  "world history",
	"E":  "history of the Americas",
	"F":  "local history of the Americas",
	"G":  "geography and anthropology",
	"GV": "recreation and leisure",
	"H":  "social sciences",
	"HB": "economic theory",
	"HD": "industries and land use",
	"HF": "commerce",
	"HQ": "the family and gender",
	"J":  "political science",
	"K":  "law",
	"L":  "education",
	"LB": "theory and practice of education",
	"M":  "music",
	"ML": "literature on music",
	"N":  "fine arts",
	"NA": "architecture",
	"P":  "language and literature",
	"PN": "literature, general",
	"PR": "English literature",
	"PS": "American literature",
	"PZ": "juvenile literature",
	"Q":  "science",
	"QA": "mathematics and computing",
	"QB": "astronomy",
	"QC": "physics",
	"QD": "chemistry",
	"QE": "geology",
	"QH": "natural history",
	"QK": "botany",
	"QL": "zoology",
	"QP": "physiology",
	"R":  "medicine",
	"RC": "internal medicine",
	"S":  "agriculture",
	"SB": "plant culture",
	"T":  "technology",
	"TA": "engineering, general",
	"TK": "electrical engineering",
	"TP": "chemical technology",
	"U":  "military science",
	"V":  "naval science",
	"Z":  "bibliography and library science",
	"ZA": "information resources",
}

// Of looks a class letter group up in the schedules, falling back to the broader
// group when the exact letters are not listed. It answers with nothing when the
// letters are not in the schedules at all, which is what a local collection
// looks like.
func Of(letters string) *Class {
	upper := strings.ToUpper(strings.TrimSpace(letters))
	for cut := len(upper); cut >= 1; cut-- {
		prefix := upper[:cut]
		if subject, ok := classes[prefix]; ok {
			return &Class{Letters: prefix, Subject: subject}
		}
	}
	return nil
}

// Known reports whether a class letter group is in the schedules.
func Known(letters string) bool { return Of(letters) != nil }

// All lists the schedules in letter order.
func All() []Class {
	letters := make([]string, 0, len(classes))
	for group := range classes {
		letters = append(letters, group)
	}
	sort.Strings(letters)
	out := make([]Class, 0, len(letters))
	for _, group := range letters {
		out = append(out, Class{Letters: group, Subject: classes[group]})
	}
	return out
}

// Count is how many entries the schedules hold.
func Count() int { return len(classes) }
