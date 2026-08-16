package cli

import "sort"

// Shelf is one of the example shelf lists shipped with the tool. They double as
// the fixtures the shelf reader is exercised against.
type Shelf struct {
	Name  string
	About string
	Text  string
}

var builtins = map[string]Shelf{
	"mathematics": {
		Name:  "mathematics",
		About: "a bay of computing books that reads in order",
		Text: `# a well kept shelf
SPAN QA75 - QA76.95
QA75.5 .A44 1998        | b1001
QA76 .C66 2001          | b1002
QA76.73 .C15 S73 2016   | b1003
QA76.73 .G63 D66 2015   | b1004
QA76.73 .G63 K47 2019   | b1005
QA76.9 .A43 C67 2009    | b1006
`,
	},
	"cutters": {
		Name:  "cutters",
		About: "five books whose cutters differ only after the letter",
		Text: `# cutter digits are decimals: G6, G63, G638, G7, G75
SPAN QA76 - QA77
QA76.73 .G6 A11 2001    | b2001
QA76.73 .G63 B22 2002   | b2002
QA76.73 .G638 C33 2003  | b2003
QA76.73 .G7 D44 2004    | b2004
QA76.73 .G75 E55 2005   | b2005
`,
	},
	"misfiled": {
		Name:  "misfiled",
		About: "one book put back in the wrong place in the middle of the bay",
		Text: `# b3003 belongs two places to the left
SPAN QA75 - QA76.95
QA75.5 .A44 1998        | b3001
QA76.73 .G63 K47 2019   | b3002
QA76 .C66 2001          | b3003
QA76.9 .A43 C67 2009    | b3004
`,
	},
	"tailend": {
		Name:  "tailend",
		About: "a bay whose very last book is in the wrong place",
		Text: `# b4005 belongs before b4004
SPAN QA75 - QA76.95
QA75.5 .A44 1998        | b4001
QA76 .C66 2001          | b4002
QA76.73 .G63 K47 2019   | b4003
QA76.9 .A43 C67 2009    | b4004
QA76.5 .B76 1994        | b4005
`,
	},
	"strays": {
		Name:  "strays",
		About: "an engineering book left on a mathematics shelf",
		Text: `# b5003 is class TK on a QA shelf
SPAN QA75 - QA76.95
QA75.5 .A44 1998        | b5001
QA76 .C66 2001          | b5002
TK5105.888 .B47 2016    | b5003
QA76.9 .A43 C67 2009    | b5004
QA76.95 .D45 2011       | b5005
`,
	},
	"dupes": {
		Name:  "dupes",
		About: "two copies of one title standing side by side",
		Text: `# b6001 and b6002 carry the same call number
SPAN QA75 - QA76.95
QA76 .C66 2001          | b6001
QA76 .C66 2001          | b6002
QA76.73 .G63 K47 2019   | b6003
`,
	},
	"local": {
		Name:  "local",
		About: "a local collection shelved under letters the schedules do not use",
		Text: `# XX is a house class, not a Library of Congress one
SPAN XX100 - XX199
XX101 .A1 2001          | b7001
XX150 .B2 2002          | b7002
XX199 .C3 2003          | b7003
`,
	},
	"typo": {
		Name:  "typo",
		About: "a shelf list with a typed-in call number that has junk on the end",
		Text: `# b8002 has oops typed after the year
SPAN QA75 - QA76.95
QA76 .C66 2001          | b8001
QA76 .C66 2001 oops     | b8002
QA76.73 .G63 K47 2019   | b8003
`,
	},
}

// Builtin looks an example shelf up by name.
func Builtin(name string) (Shelf, bool) {
	s, ok := builtins[name]
	return s, ok
}

// Builtins lists the example shelves by name.
func Builtins() []Shelf {
	names := make([]string, 0, len(builtins))
	for name := range builtins {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Shelf, 0, len(names))
	for _, name := range names {
		out = append(out, builtins[name])
	}
	return out
}
