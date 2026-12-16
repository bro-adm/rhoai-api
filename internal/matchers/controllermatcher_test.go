package matchers

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/parsers"
)

type stubController struct {
	key    string
	values []string
	err    error
}

func (c stubController) Key() string { return c.key }

func (c stubController) List(ctx context.Context) ([]string, error) { return c.values, c.err }

func TestControllerMatcher(t *testing.T) {
	m := NewControllerMatcher[parsers.Term](stubController{key: "organization", values: []string{"org1", "org2"}})

	if m.Key() != "organization" {
		t.Errorf("Key() = %q, want %q", m.Key(), "organization")
	}

	got, err := m.Match(context.Background(), []parsers.Term{literal("org1")})
	if err != nil {
		t.Fatalf("Match() error = %v", err)
	}
	want := &MatcherResult{Matched: []string{"org1"}, Filtered: []string{"org2"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Match() = %+v, want %+v", got, want)
	}
}

func TestControllerMatcherListError(t *testing.T) {
	m := NewControllerMatcher[parsers.Term](stubController{key: "organization", err: errors.New("list failed")})

	_, err := m.Match(context.Background(), []parsers.Term{literal("org1")})
	if err == nil {
		t.Fatal("Match() error = nil, want error")
	}
}
