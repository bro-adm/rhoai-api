package matchers

import (
	"context"
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/token"
)

func TestUserMatcher(t *testing.T) {
	tt := []struct {
		name  string
		user  string
		terms []parsers.Term
		want  *MatcherResult
	}{
		{
			name:  "own literal matches",
			user:  "alice",
			terms: []parsers.Term{literal("alice")},
			want:  &MatcherResult{Matched: []string{"alice"}},
		},
		{
			name:  "other literal is filtered and unknown",
			user:  "alice",
			terms: []parsers.Term{literal("bob")},
			want:  &MatcherResult{Filtered: []string{"alice"}, Unknown: []string{"bob"}},
		},
		{
			name:  "regex matching the username matches",
			user:  "alice",
			terms: []parsers.Term{regex("^(alice)$")},
			want:  &MatcherResult{Matched: []string{"alice"}},
		},
		{
			name:  "regex alternation keeps unknown users",
			user:  "alice",
			terms: []parsers.Term{regex("alice|bob")},
			want:  &MatcherResult{Matched: []string{"alice"}, Unknown: []string{"bob"}},
		},
		{
			name:  "negated other user matches",
			user:  "alice",
			terms: []parsers.Term{negated(literal("bob"))},
			want:  &MatcherResult{Matched: []string{"alice"}},
		},
		{
			name:  "negated own user is filtered",
			user:  "alice",
			terms: []parsers.Term{negated(literal("alice"))},
			want:  &MatcherResult{Filtered: []string{"alice"}},
		},
		{
			name:  "no user context leaves term values unknown",
			user:  "",
			terms: []parsers.Term{literal("alice")},
			want:  &MatcherResult{Unknown: []string{"alice"}},
		},
		{
			name:  "no terms select the whole user domain",
			user:  "alice",
			terms: nil,
			want:  &MatcherResult{Matched: []string{"alice"}},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			m := NewUserMatcher[parsers.Term]()

			if m.Key() != defaultKeyUser {
				t.Errorf("Key() = %q, want %q", m.Key(), defaultKeyUser)
			}
			ctx := context.Background()
			if tc.user != "" {
				ctx = token.WithUser(ctx, &token.UserContext{Username: tc.user})
			}
			got, err := m.Match(ctx, tc.terms)
			if err != nil {
				t.Fatalf("Match() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Match() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestUserMatcherKeyOverride(t *testing.T) {
	m := NewUserMatcherWithKey[parsers.Term]("subject")

	if m.Key() != "subject" {
		t.Errorf("Key() = %q, want %q", m.Key(), "subject")
	}
}
