package matchers

import (
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

func literal(value string) parsers.Term {
	return parsers.NewTerm(parsers.TermLiteral, value, false)
}

func regex(pattern string) parsers.Term {
	return parsers.NewTerm(parsers.TermRegex, pattern, false)
}

func negated(t parsers.Term) parsers.Term {
	return parsers.NewTerm(t.Kind(), t.Value(), true)
}

func TestMatchAgainstValues(t *testing.T) {
	tt := []struct {
		name   string
		values []string
		terms  []parsers.Term
		want   *MatcherResult
	}{
		{
			name:   "literal term with no known values is unknown",
			values: nil,
			terms:  []parsers.Term{literal("org1")},
			want:   &MatcherResult{Unknown: []string{"org1"}},
		},
		{
			name:   "duplicate literals deduplicate",
			values: nil,
			terms:  []parsers.Term{literal("org1"), literal("org1")},
			want:   &MatcherResult{Unknown: []string{"org1"}},
		},
		{
			name:   "contradictory literals resolve to nothing",
			values: nil,
			terms:  []parsers.Term{literal("org1"), literal("org2")},
			want:   &MatcherResult{},
		},
		{
			name:   "anchored regex alternation with no known values is unknown",
			values: nil,
			terms:  []parsers.Term{regex("^(org1|org2)$")},
			want:   &MatcherResult{Unknown: []string{"org1", "org2"}},
		},
		{
			name:   "unanchored regex alternation with no known values is unknown",
			values: nil,
			terms:  []parsers.Term{regex("org1|org2")},
			want:   &MatcherResult{Unknown: []string{"org1", "org2"}},
		},
		{
			name:   "wildcard regex selects all known values",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{regex(".*")},
			want:   &MatcherResult{Matched: []string{"org1", "org2"}},
		},
		{
			name:   "wildcard regex alongside literal filters known values",
			values: []string{"org1", "org2", "org3"},
			terms:  []parsers.Term{regex(".*"), literal("org1")},
			want:   &MatcherResult{Matched: []string{"org1"}, Filtered: []string{"org2", "org3"}},
		},
		{
			name:   "regex expands against known values",
			values: []string{"tenant-a", "tenant-b", "tenant-c"},
			terms:  []parsers.Term{regex("tenant-[ab]")},
			want:   &MatcherResult{Matched: []string{"tenant-a", "tenant-b"}, Filtered: []string{"tenant-c"}},
		},
		{
			name:   "regex matching no known value filters everything and keeps the alternative unknown",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{regex("org9")},
			want:   &MatcherResult{Filtered: []string{"org1", "org2"}, Unknown: []string{"org9"}},
		},
		{
			name:   "negated term filters known values",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{literal("org1"), negated(literal("org2"))},
			want:   &MatcherResult{Matched: []string{"org1"}, Filtered: []string{"org2"}},
		},
		{
			name:   "negated term alone filters known values",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{negated(literal("org1"))},
			want:   &MatcherResult{Matched: []string{"org2"}, Filtered: []string{"org1"}},
		},
		{
			name:   "literal outside known values is unknown",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{literal("org3")},
			want:   &MatcherResult{Filtered: []string{"org1", "org2"}, Unknown: []string{"org3"}},
		},
		{
			name:   "regex alternation splits matched filtered and unknown",
			values: []string{"org1", "org2"},
			terms:  []parsers.Term{regex("^(org1|org3)$")},
			want: &MatcherResult{
				Matched:  []string{"org1"},
				Filtered: []string{"org2"},
				Unknown:  []string{"org3"},
			},
		},
		{
			name:   "no terms select all known values",
			values: []string{"org1", "org2"},
			terms:  nil,
			want:   &MatcherResult{Matched: []string{"org1", "org2"}},
		},
		{
			name:   "no terms and no values resolve to nothing",
			values: nil,
			terms:  nil,
			want:   &MatcherResult{},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got := matchAgainstValues(tc.values, tc.terms)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("matchAgainstValues() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
