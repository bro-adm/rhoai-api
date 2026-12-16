package parsers

import (
	"reflect"
	"testing"
)

func TestStripAnchoredGroup(t *testing.T) {
	cases := []struct {
		in  string
		out string
	}{
		{in: "^(org1|org2)$", out: "org1|org2"},
		{in: "^(org1)$", out: "org1"},
		{in: "^(org1|(org2|org3))$", out: "org1|(org2|org3)"},
		{in: "^()$", out: ""},
		{in: "org1|org2", out: "org1|org2"},
		{in: "^org1", out: "^org1"},
		{in: "org1$", out: "org1$"},
		{in: "^(org1|org2", out: "^(org1|org2"},
		{in: "^(org1|org2)-prod$", out: "^(org1|org2)-prod$"},
		{in: "^(org1|org2)$ ", out: "^(org1|org2)$ "},
		{in: `^(org1)\)$`, out: `org1)\`},
		{in: "^(org1)|(org2)$", out: "org1)|(org2"},
		{in: "", out: ""},
	}

	for _, tc := range cases {
		if got := StripAnchoredGroup(tc.in); got != tc.out {
			t.Errorf("StripAnchoredGroup(%q) = %q, want %q", tc.in, got, tc.out)
		}
	}
}

func TestDedupeValues(t *testing.T) {
	cases := []struct {
		in  []string
		out []string
	}{
		{in: nil, out: nil},
		{in: []string{}, out: []string{}},
		{in: []string{"org1"}, out: []string{"org1"}},
		{in: []string{"a", "a"}, out: []string{"a"}},
		{in: []string{"", "", "org1"}, out: []string{"", "org1"}},
		{in: []string{"org1", "ORG1"}, out: []string{"org1", "ORG1"}},
		{in: []string{"org1", "org2", "org3"}, out: []string{"org1", "org2", "org3"}},
		{in: []string{"org1", "org2", "org1", "org3", "org2"}, out: []string{"org1", "org2", "org3"}},
	}

	for _, tc := range cases {
		if got := DedupeValues(tc.in); !reflect.DeepEqual(got, tc.out) {
			t.Errorf("DedupeValues(%v) = %v, want %v", tc.in, got, tc.out)
		}
	}
}

func TestDedupeValuesLeavesInputUnmodified(t *testing.T) {
	in := []string{"a", "b", "a"}

	out := DedupeValues(in)
	out[0] = "mutated"

	if want := []string{"a", "b", "a"}; !reflect.DeepEqual(in, want) {
		t.Errorf("input = %v, want %v", in, want)
	}
}
