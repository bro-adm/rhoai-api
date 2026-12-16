package promql

import (
	"github.com/prometheus/prometheus/model/labels"
	promqlparser "github.com/prometheus/prometheus/promql/parser"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

type Parser struct{}

type termCollector struct {
	pq *parsers.ParsedQuery[parsers.Term]
}

func (c *termCollector) Visit(node promqlparser.Node, _ []promqlparser.Node) (promqlparser.Visitor, error) {
	if vs, ok := node.(*promqlparser.VectorSelector); ok {
		for _, m := range vs.LabelMatchers {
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
			c.pq.AddTerm(m.Name, parsers.NewTerm(kind, m.Value, negate))
		}
	}
	return c, nil
}

func (Parser) Parse(query string) (*parsers.ParsedQuery[parsers.Term], error) {
	pq := parsers.NewParsedQuery[parsers.Term]()

	if query == "" {
		return pq, nil
	}

	expr, err := promqlparser.NewParser(promqlparser.Options{}).ParseExpr(query)
	if err != nil {
		return nil, err
	}

	if err := promqlparser.Walk(&termCollector{pq: pq}, expr, nil); err != nil {
		return nil, err
	}

	return pq, nil
}
