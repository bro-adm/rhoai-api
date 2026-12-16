package matchers

import (
	"context"

	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/token"
)

const defaultKeyUser = "user_id"

type userMatcher[T parsers.Term] struct {
	key string
}

func NewUserMatcher[T parsers.Term]() Matcher[T] {
	return userMatcher[T]{key: defaultKeyUser}
}

func NewUserMatcherWithKey[T parsers.Term](key string) Matcher[T] {
	return userMatcher[T]{key: key}
}

func (m userMatcher[T]) Key() string { return m.key }

func (userMatcher[T]) Match(ctx context.Context, terms []T) (*MatcherResult, error) {
	var values []string
	if user := token.UserFromContext(ctx); user != nil && user.Username != "" {
		values = []string{user.Username}
	}
	return matchAgainstValues(values, terms), nil
}
