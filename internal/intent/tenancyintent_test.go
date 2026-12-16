package intent

import (
	"context"
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/controllers"
	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/token"
)

func TestTenancyIntentClassify(t *testing.T) {
	i := NewTenancyIntent("user_id", controllers.KeyOrganization, controllers.KeyAITenant)
	ctx := token.WithUser(context.Background(), &token.UserContext{Username: "alice"})

	tt := []struct {
		name   string
		values map[string]*matchers.MatcherResult
		want   QueryIntentResponse
	}{{
		name:   "empty values are platform-only admin",
		values: map[string]*matchers.MatcherResult{},
		want:   QueryIntentResponse{},
	}, {
		name:   "personal user values are regular",
		values: map[string]*matchers.MatcherResult{"user_id": {Matched: []string{"alice"}}},
		want:   QueryIntentResponse{User: "alice"},
	}, {
		name:   "foreign user values stay out of scope",
		values: map[string]*matchers.MatcherResult{"user_id": {Unknown: []string{"bob"}}},
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				"user_id": {Unknown: []string{"bob"}},
			},
		},
	}, {
		name:   "single org value requires the org admin",
		values: map[string]*matchers.MatcherResult{controllers.KeyOrganization: {Unknown: []string{"org1"}}},
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyOrganization},
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
			},
		},
	}, {
		name:   "multiple org values require the platform admin",
		values: map[string]*matchers.MatcherResult{controllers.KeyOrganization: {Unknown: []string{"org1", "org2"}}},
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1", "org2"}},
			},
		},
	}, {
		name:   "seen tenant without values still lists the tenant admin",
		values: map[string]*matchers.MatcherResult{controllers.KeyAITenant: {}},
		want:   QueryIntentResponse{AdminTypes: []string{controllers.KeyAITenant}},
	}, {
		name: "personal user values drop admin types but keep domains",
		values: map[string]*matchers.MatcherResult{
			"user_id":                   {Matched: []string{"alice"}},
			controllers.KeyOrganization: {Unknown: []string{"org1"}},
			controllers.KeyAITenant:     {Unknown: []string{"tenant-a"}},
		},
		want: QueryIntentResponse{
			User: "alice",
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
				controllers.KeyAITenant:     {Unknown: []string{"tenant-a"}},
			},
		},
	}}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got := i.Classify(ctx, tc.values)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Classify() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
