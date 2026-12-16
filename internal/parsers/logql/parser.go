package logql

import (
	logqlv2 "github.com/observatorium/api/logql/v2"
	"github.com/prometheus/prometheus/model/labels"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

type Parser struct{}

func (Parser) Parse(query string) (*parsers.ParsedQuery[parsers.Term], error) {
	pq := parsers.NewParsedQuery[parsers.Term]()

	if query == "" {
		return pq, nil
	}

	expr, err := logqlv2.ParseExpr(query)
	if err != nil {
		return nil, err
	}

	expr.Walk(func(e any) {
		le, ok := e.(*logqlv2.StreamMatcherExpr)
		if !ok {
			return
		}
		for _, m := range le.Matchers() {
			var kind parsers.TermKind
			var negate bool
			switch m.Type {
			case labels.MatchEqual:
				kind = parsers.TermLiteral
			case labels.MatchRegexp:
				kind = parsers.TermRegex
			case labels.MatchNotEqual:
				kind, negate = parsers.TermLiteral, true
			case labels.MatchNotRegexp:
				kind, negate = parsers.TermRegex, true
			}
			pq.AddTerm(m.Name, parsers.NewTerm(kind, m.Value, negate))
		}
	})

	return pq, nil
}
