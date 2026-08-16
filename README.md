# shelfmark

`shelfmark` is a command line tool for Library of Congress call numbers: it reads
them, puts them in shelf order, prints spine labels, and reads a shelf back to
find what has been put in the wrong place.

Everything is the Go standard library. There is no network access, no database
and no external tooling.

## Why this is not just string sorting

Shelf order is not alphabetical order, and the rules trip up everybody at least
once:

- The class letters sort as letters, and a shorter group comes first, so `Q` is
  before `QA` is before `QB`.
- The class number sorts as a **number**, so `QA 9` is before `QA 76` is before
  `QA 100`. Sorting those as text puts `QA 100` in the middle.
- The digits of a cutter are a **decimal fraction**. `.G63` means G and 0.63, so
  it shelves _before_ `.G7`, which means G and 0.7. This is the rule that puts
  books in the wrong place most often.
- A shelf end labelled `... - QA76.95` holds everything that starts `QA76.95`,
  whatever cutter or year follows.
- The same call number turns up written half a dozen ways, and all of them have
  to read as the same call number.

## Anatomy of a call number

```
QA 76.73 .G63 K47 2019 v.2
^^ ^^^^^ ^^^^ ^^^ ^^^^ ^^^
|  |     |    |   |    work mark
|  |     |    |   year
|  |     |    second cutter
|  |     first cutter
|  class number, read as a number
class letters
```

## Commands

```
shelfmark shelves                          list the example shelf lists
shelfmark classes                          the class letters and what they stand for
shelfmark parse "QA76.73 .G63 K47 2019"    read a call number apart
shelfmark key   "QA76.73 .G63 K47 2019"    the sort key it indexes under
shelfmark compare "QA76.73 .G63" "QA76.73 .G7"
shelfmark source -shelf mathematics        the shelf list as written
shelfmark span   -shelf mathematics         the range the shelf is labelled with
shelfmark list   -shelf misfiled            the shelf as it stands
shelfmark sort   -shelf misfiled            the shelf in shelf order
shelfmark label  -shelf dupes -location REF spine labels
shelfmark read   -shelf misfiled            what is wrong with the shelf
```

Any shelf command takes `-file <path>` instead of `-shelf <name>`.

A shelf list is a `SPAN` line and then one item per line, the call number and the
barcode separated by a bar:

```
SPAN QA75 - QA76.95
QA75.5 .A44 1998        | b1001
QA76 .C66 2001          | b1002
```

Exit codes: `0` the command ran and found nothing wrong, `1` the input could not
be read, `2` the command ran but the shelf reader found something.

## Example

```
$ shelfmark read -shelf misfiled
shelf misfiled: QA 75 - QA 76.95 (QA: mathematics and computing)
4 items on QA 75 - QA 76.95, verdict misfile
1 misfiles, 0 notes, rules order
  misfile order     position  3  QA 76 .C66 2001 stands after QA 76.73 .G63 .K47 2019 but shelves before it
```

```
$ shelfmark compare "QA76.73 .G63" "QA76.73 .G7"
QA 76.73 .G63 shelves before QA 76.73 .G7
```

## The shelf reader

Four things are worth reporting when walking a shelf:

| Rule        | What it means                                             |
| ----------- | --------------------------------------------------------- |
| `order`     | this book shelves before the one to its left              |
| `range`     | this book is outside the range the shelf is labelled with |
| `duplicate` | two neighbours carry the same call number                 |
| `stray`     | this book is from another class letter group              |

## Layout

```
cmd/shelfmark/      process entry point
internal/mark/      the call number parser
internal/order/     shelf order: letters, numbers and cutter fractions
internal/schedule/  the class letters and what they stand for
internal/span/      the ranges shelves and bays are labelled with
internal/shelf/     reading a shelf and reporting what is wrong
internal/label/     spine labels
internal/cli/       command dispatch and the example shelves
```

## Building and testing

```
go build ./...
go test -timeout=120s -count=1 ./...
docker build -t shelfmark .
docker run --rm shelfmark read -shelf strays
```
