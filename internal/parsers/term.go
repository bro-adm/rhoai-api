package parsers

type TermKind int

const (
	TermLiteral TermKind = iota
	TermRegex
)

type Term interface {
	Kind() TermKind
	Value() string
	Negated() bool
	Fits(value string) bool
	Literals() ([]string, bool)
}
