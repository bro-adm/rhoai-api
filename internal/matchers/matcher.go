package matchers

import (
	"context"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

type MatcherResult struct {
	Matched  []string // given values, the ones that were specified in the terms
	Filtered []string // given values, the ones that were not matched by any term
	Unknown  []string // given values, these are term values on the matcher key that are seen as an outer scoped value
}

func (r *MatcherResult) IsFullyMatched() bool {
	return r != nil && len(r.Matched) == 1 && len(r.Unknown) == 0
}

type Matcher[T parsers.Term] interface {
	Key() string
	Match(ctx context.Context, terms []T) (*MatcherResult, error)
}

func matchAgainstValues[T parsers.Term](values []string, terms []T) *MatcherResult {
	res := &MatcherResult{}

	dedupedValues := parsers.DedupeValues(values)
	knownSet := make(map[string]struct{}, len(dedupedValues))
	for _, v := range dedupedValues {
		knownSet[v] = struct{}{}
	}

	literalSets := make([]map[string]struct{}, len(terms))
	var requested []string

	for i, term := range terms {
		if !term.Negated() {
			switch term.Kind() {
			case parsers.TermLiteral:
				requested = append(requested, term.Value())
			case parsers.TermRegex:
				if lits, ok := term.Literals(); ok {
					set := make(map[string]struct{}, len(lits))
					for _, l := range lits {
						set[l] = struct{}{}
					}
					literalSets[i] = set
					requested = append(requested, lits...)
				}
			}
		}
	}

	fits := func(v string) bool {
		for i, term := range terms {
			if set := literalSets[i]; set != nil {
				if _, ok := set[v]; !ok {
					return false
				}
				continue
			}
			if !term.Fits(v) {
				return false
			}
		}
		return true
	}

	for _, v := range dedupedValues {
		if fits(v) {
			res.Matched = append(res.Matched, v)
		} else {
			res.Filtered = append(res.Filtered, v)
		}
	}

	for _, req := range parsers.DedupeValues(requested) {
		if _, ok := knownSet[req]; !ok && fits(req) {
			res.Unknown = append(res.Unknown, req)
		}
	}

	return res
}
