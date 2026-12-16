package matchers

import (
	"context"

	"github.com/opendatahub/tenancy-api/internal/controllers"
	"github.com/opendatahub/tenancy-api/internal/parsers"
)

type controllerMatcher[T parsers.Term] struct {
	controller controllers.DomainController
}

func NewControllerMatcher[T parsers.Term](c controllers.DomainController) Matcher[T] {
	return controllerMatcher[T]{controller: c}
}

func (m controllerMatcher[T]) Key() string { return m.controller.Key() }

func (m controllerMatcher[T]) Match(ctx context.Context, terms []T) (*MatcherResult, error) {
	known, err := m.controller.List(ctx)
	if err != nil {
		return nil, err
	}
	return matchAgainstValues(known, terms), nil
}
