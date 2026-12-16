package logql

import (
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

func TestParseExtractsTerms(t *testing.T) {
	parser := Parser{}

	pq, err := parser.Parse(`{organization="org1", organization=~"org1|org2", user_id!="bob", job="api"} |= "error"`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if want := []string{"job", "organization", "user_id"}; !reflect.DeepEqual(pq.Keys(), want) {
		t.Errorf("Keys() = %v, want %v", pq.Keys(), want)
	}

	org := pq.Terms("organization")
	wantOrg := []parsers.Term{
		parsers.NewTerm(parsers.TermLiteral, "org1", false),
		parsers.NewTerm(parsers.TermRegex, "org1|org2", false),
	}
	if !reflect.DeepEqual(org, wantOrg) {
		t.Errorf("Terms(organization) = %+v, want %+v", org, wantOrg)
	}

	wantUser := []parsers.Term{parsers.NewTerm(parsers.TermLiteral, "bob", true)}
	if got := pq.Terms("user_id"); !reflect.DeepEqual(got, wantUser) {
		t.Errorf("Terms(user_id) = %+v, want %+v", got, wantUser)
	}

	wantJob := []parsers.Term{parsers.NewTerm(parsers.TermLiteral, "api", false)}
	if got := pq.Terms("job"); !reflect.DeepEqual(got, wantJob) {
		t.Errorf("Terms(job) = %+v, want %+v", got, wantJob)
	}

	if got := pq.Terms("missing"); got != nil {
		t.Errorf("Terms(missing) = %+v, want nil", got)
	}
}

func TestParseNegatedRegexTerm(t *testing.T) {
	pq, err := Parser{}.Parse(`{job!~"api|web"}`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	want := []parsers.Term{parsers.NewTerm(parsers.TermRegex, "api|web", true)}
	if got := pq.Terms("job"); !reflect.DeepEqual(got, want) {
		t.Errorf("Terms(job) = %+v, want %+v", got, want)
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
	if _, err := parser.Parse(`{`); err == nil {
		t.Error("Parse() error = nil, want parse error")
	}
}
