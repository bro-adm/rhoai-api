package promql

import (
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

func TestParseExtractsTerms(t *testing.T) {
	parser := Parser{}

	pq, err := parser.Parse(`up{job="api", cluster=~"c1|c2", node!="n1"}`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	wantJob := []parsers.Term{parsers.NewTerm(parsers.TermLiteral, "api", false)}
	if got := pq.Terms("job"); !reflect.DeepEqual(got, wantJob) {
		t.Errorf("Terms(job) = %+v, want %+v", got, wantJob)
	}

	wantCluster := []parsers.Term{parsers.NewTerm(parsers.TermRegex, "c1|c2", false)}
	if got := pq.Terms("cluster"); !reflect.DeepEqual(got, wantCluster) {
		t.Errorf("Terms(cluster) = %+v, want %+v", got, wantCluster)
	}

	wantNode := []parsers.Term{parsers.NewTerm(parsers.TermLiteral, "n1", true)}
	if got := pq.Terms("node"); !reflect.DeepEqual(got, wantNode) {
		t.Errorf("Terms(node) = %+v, want %+v", got, wantNode)
	}

	wantName := []parsers.Term{parsers.NewTerm(parsers.TermLiteral, "up", false)}
	if got := pq.Terms("__name__"); !reflect.DeepEqual(got, wantName) {
		t.Errorf("Terms(__name__) = %+v, want %+v", got, wantName)
	}

	if got := pq.Terms("missing"); got != nil {
		t.Errorf("Terms(missing) = %+v, want nil", got)
	}
}

func TestParseMultipleSelectors(t *testing.T) {
	parser := Parser{}

	pq, err := parser.Parse(`sum(rate(http_requests_total{ns="a"}[5m])) + sum(rate(http_requests_total{ns=~"b.*"}[5m]))`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	want := []parsers.Term{
		parsers.NewTerm(parsers.TermLiteral, "a", false),
		parsers.NewTerm(parsers.TermRegex, "b.*", false),
	}
	if got := pq.Terms("ns"); !reflect.DeepEqual(got, want) {
		t.Errorf("Terms(ns) = %+v, want %+v", got, want)
	}
}

func TestParseEmptyQuery(t *testing.T) {
	pq, err := Parser{}.Parse("")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(pq.Keys()) != 0 {
		t.Errorf("Keys() = %v, want empty", pq.Keys())
	}
}

func TestParseInvalidQuery(t *testing.T) {
	parser := Parser{}
	if _, err := parser.Parse(`up{`); err == nil {
		t.Error("Parse() error = nil, want parse error")
	}
}
