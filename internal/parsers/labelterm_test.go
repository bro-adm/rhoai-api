package parsers

import (
	"reflect"
	"testing"
)

func TestTermFits(t *testing.T) {
	cases := []struct {
		name  string
		term  Term
		value string
		out   bool
	}{
		{name: "literal matches equal value", term: NewTerm(TermLiteral, "org1", false), value: "org1", out: true},
		{name: "literal rejects other value", term: NewTerm(TermLiteral, "org1", false), value: "org2", out: false},
		{name: "regex matches value", term: NewTerm(TermRegex, "tenant-[ab]", false), value: "tenant-a", out: true},
		{name: "regex rejects non-matching value", term: NewTerm(TermRegex, "tenant-[ab]", false), value: "tenant-c", out: false},
		{name: "regex is fully anchored", term: NewTerm(TermRegex, "org", false), value: "org1", out: false},
		{name: "regex with redundant anchors matches", term: NewTerm(TermRegex, "^(org1|org2)$", false), value: "org2", out: true},
		{name: "negated literal inverts", term: NewTerm(TermLiteral, "org1", true), value: "org2", out: true},
		{name: "negated regex inverts", term: NewTerm(TermRegex, "tenant-[ab]", true), value: "tenant-c", out: true},
		{name: "invalid regex matches nothing", term: NewTerm(TermRegex, "a(", false), value: "a(", out: false},
		{name: "negated invalid regex fails closed", term: NewTerm(TermRegex, "a(", true), value: "org1", out: false},
		{name: "dot matches newline", term: NewTerm(TermRegex, "org1.*org2", false), value: "org1\norg2", out: true},
		{name: "unknown kind fits nothing", term: NewTerm(TermKind(99), "org1", false), value: "org1", out: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.term.Fits(tc.value); got != tc.out {
				t.Errorf("Term%+v.Fits(%q) = %v, want %v", tc.term, tc.value, got, tc.out)
			}
		})
	}
}

func TestTermLiterals(t *testing.T) {
	cases := []struct {
		name string
		term Term
		out  []string
		ok   bool
	}{
		{name: "anchored alternation", term: NewTerm(TermRegex, "^(org1|org2)$", false), out: []string{"org1", "org2"}, ok: true},
		{name: "unanchored alternation", term: NewTerm(TermRegex, "org1|org2", false), out: []string{"org1", "org2"}, ok: true},
		{name: "single anchored value", term: NewTerm(TermRegex, "^org1$", false), out: []string{"org1"}, ok: true},
		{name: "per-branch anchors", term: NewTerm(TermRegex, "^org1$|^org2$", false), out: []string{"org1", "org2"}, ok: true},
		{name: "mixed partial anchors", term: NewTerm(TermRegex, "^org1|org2$", false), out: []string{"org1", "org2"}, ok: true},
		{name: "single-character wildcard is not literal", term: NewTerm(TermRegex, "org.1", false), out: nil, ok: false},
		{name: "wildcard is not literal", term: NewTerm(TermRegex, ".*", false), out: nil, ok: false},
		{name: "empty alternative is not literal", term: NewTerm(TermRegex, "^(org1|)$", false), out: nil, ok: false},
		{name: "negated regex has no literals", term: NewTerm(TermRegex, "org1", true), out: nil, ok: false},
		{name: "literal term has no literals", term: NewTerm(TermLiteral, "org1", false), out: nil, ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.term.Literals()
			if ok != tc.ok || !reflect.DeepEqual(got, tc.out) {
				t.Errorf("Term%+v.Literals() = (%v, %v), want (%v, %v)", tc.term, got, ok, tc.out, tc.ok)
			}
		})
	}
}
