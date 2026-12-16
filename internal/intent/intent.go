package intent

import (
	"context"
	"errors"
	"slices"

	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/parsers"
)

var ErrInvalidQuery = errors.New("invalid query")

type Intent interface {
	Classify(ctx context.Context, values map[string]*matchers.MatcherResult) QueryIntentResponse
}

type DomainResult struct {
	Matched []string `json:"matched,omitempty"`
	Unknown []string `json:"unknown,omitempty"`
}

type QueryIntentResponse struct {
	AdminTypes []string                `json:"adminTypes,omitempty"`
	Domains    map[string]DomainResult `json:"domains,omitempty"`
	User       string                  `json:"user,omitempty"`
}

type CompositeIntent[T parsers.Term] struct {
	parser   parsers.QueryParser[T]
	matchers []matchers.Matcher[T]
	intents  []Intent
}

func NewCompositeIntent[T parsers.Term](parser parsers.QueryParser[T], ms []matchers.Matcher[T], intents ...Intent) *CompositeIntent[T] {
	return &CompositeIntent[T]{parser: parser, matchers: ms, intents: intents}
}

func (c *CompositeIntent[T]) Classify(ctx context.Context, query string) (QueryIntentResponse, error) {
	pq, err := c.parser.Parse(query)
	if err != nil {
		return QueryIntentResponse{}, errors.Join(ErrInvalidQuery, err)
	}
	keys := pq.Keys()
	values := map[string]*matchers.MatcherResult{}
	for _, m := range c.matchers {
		if !slices.Contains(keys, m.Key()) {
			continue
		}
		res, err := m.Match(ctx, pq.Terms(m.Key()))
		if err != nil {
			return QueryIntentResponse{}, err
		}
		values[m.Key()] = res
	}
	resp := QueryIntentResponse{}
	for _, in := range c.intents {
		resp = merge(resp, in.Classify(ctx, values))
	}
	return resp, nil
}

func merge(a, b QueryIntentResponse) QueryIntentResponse {
	resp := QueryIntentResponse{
		AdminTypes: append(a.AdminTypes, b.AdminTypes...),
		Domains:    mergeDomains(a.Domains, b.Domains),
	}
	if a.User != "" {
		resp.User = a.User
	} else {
		resp.User = b.User
	}
	return resp
}

func mergeDomains(a, b map[string]DomainResult) map[string]DomainResult {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	for k, v := range b {
		a[k] = v
	}
	return a
}
