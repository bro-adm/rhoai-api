package parsers

import (
	"regexp"
	"strings"
)

type labelTerm struct {
	kind   TermKind
	value  string
	negate bool
}

func NewTerm(kind TermKind, value string, negate bool) Term {
	return labelTerm{kind: kind, value: value, negate: negate}
}

func (t labelTerm) Kind() TermKind { return t.kind }
func (t labelTerm) Value() string  { return t.value }
func (t labelTerm) Negated() bool  { return t.negate }

func (t labelTerm) Fits(value string) bool {
	var ok bool
	switch t.kind {
	case TermLiteral:
		ok = value == t.value
	case TermRegex:
		re, err := regexp.Compile("(?s)^(?:" + t.value + ")$")
		if err != nil {
			return false
		}
		ok = re.MatchString(value)
	default:
		return false
	}
	if t.negate {
		return !ok
	}
	return ok
}

func (t labelTerm) Literals() ([]string, bool) {
	if t.kind != TermRegex || t.negate {
		return nil, false
	}
	var literals []string
	for _, alt := range strings.Split(StripAnchoredGroup(t.value), "|") {
		alt = strings.TrimSuffix(strings.TrimPrefix(alt, "^"), "$")
		if alt == "" || regexp.QuoteMeta(alt) != alt {
			return nil, false
		}
		literals = append(literals, alt)
	}
	return literals, true
}
