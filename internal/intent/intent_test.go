package intent

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/opendatahub/tenancy-api/internal/controllers"
	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/parsers/logql"
	"github.com/opendatahub/tenancy-api/internal/token"
)

func newTestComposite(tenantMatcher matchers.Matcher[parsers.Term]) *CompositeIntent[parsers.Term] {
	parser := logql.Parser{}
	user := matchers.NewUserMatcher[parsers.Term]()
	org := matchers.NewControllerMatcher[parsers.Term](controllers.NewOrganizationController())
	return NewCompositeIntent(parser,
		[]matchers.Matcher[parsers.Term]{user, org, tenantMatcher},
		NewTenancyIntent(user.Key(), org.Key(), tenantMatcher.Key()),
	)
}

func newTestIntent() *CompositeIntent[parsers.Term] {
	return newTestComposite(matchers.NewControllerMatcher[parsers.Term](controllers.NewAITenantController()))
}

type failingController struct{}

func (failingController) Key() string { return controllers.KeyAITenant }

func (failingController) List(ctx context.Context) ([]string, error) {
	return nil, errors.New("list failed")
}

func TestClassifyInvalidQuery(t *testing.T) {
	_, err := newTestIntent().Classify(context.Background(), `{`)
	if !errors.Is(err, ErrInvalidQuery) {
		t.Errorf("Classify() error = %v, want ErrInvalidQuery", err)
	}
}

func TestClassifyMatcherError(t *testing.T) {
	i := newTestComposite(matchers.NewControllerMatcher[parsers.Term](failingController{}))

	_, err := i.Classify(context.Background(), `{ai_tenant="tenant-a"}`)
	if err == nil {
		t.Fatal("Classify() error = nil, want error")
	}
}

func TestClassify(t *testing.T) {
	tt := []struct {
		name     string
		query    string
		username string
		want     QueryIntentResponse
	}{{
		name: "empty query is platform-only admin", query: "", username: "alice",
		want: QueryIntentResponse{},
	}, {
		name: "own-user equality is regular", query: `{user_id="alice"}`, username: "alice",
		want: QueryIntentResponse{User: "alice"},
	}, {
		name:  "own-user plus org stays regular and keeps org values",
		query: `{user_id="alice", organization="org1"}`, username: "alice",
		want: QueryIntentResponse{
			User: "alice",
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
			},
		},
	}, {
		name: "other user is admin and keeps the user values out of scope", query: `{user_id="bob"}`, username: "alice",
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				"user_id": {Unknown: []string{"bob"}},
			},
		},
	}, {
		name: "user regex matching the username is regular", query: `{user_id=~"^(alice)$"}`, username: "alice",
		want: QueryIntentResponse{User: "alice"},
	}, {
		name: "user regex reaching another user is admin", query: `{user_id=~"alice|bob"}`, username: "alice",
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				"user_id": {Matched: []string{"alice"}, Unknown: []string{"bob"}},
			},
		},
	}, {
		name: "no user matcher is admin", query: `{job="api"}`, username: "alice",
		want: QueryIntentResponse{},
	}, {
		name:  "single org requires the org admin",
		query: `{organization="org1"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyOrganization},
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
			},
		},
	}, {
		name:  "multiple orgs without a tenant require platform admin",
		query: `{organization=~"^(org1|org2)$"}`, username: "alice",
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1", "org2"}},
			},
		},
	}, {
		name:  "org wildcard alongside literal keeps the literal as unknown",
		query: `{organization=~".*", organization="org1"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyOrganization},
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
			},
		},
	}, {
		name: "negative org matcher classifies as no org", query: `{organization!="org1"}`, username: "alice",
		want: QueryIntentResponse{},
	}, {
		name:  "single org plus tenant marker lists both admin types",
		query: `{organization="org1", ai_tenant="tenant-a"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyOrganization, controllers.KeyAITenant},
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1"}},
				controllers.KeyAITenant:     {Unknown: []string{"tenant-a"}},
			},
		},
	}, {
		name:  "multiple orgs plus tenant marker requires the tenant admin",
		query: `{organization=~"org1|org2", ai_tenant=~"^(tenant-a|tenant-b)$"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyAITenant},
			Domains: map[string]DomainResult{
				controllers.KeyOrganization: {Unknown: []string{"org1", "org2"}},
				controllers.KeyAITenant:     {Unknown: []string{"tenant-a", "tenant-b"}},
			},
		},
	}, {
		name:  "tenant regex resolves to unknown alternatives",
		query: `{ai_tenant=~"^(tenant-a|typo)$"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyAITenant},
			Domains: map[string]DomainResult{
				controllers.KeyAITenant: {Unknown: []string{"tenant-a", "typo"}},
			},
		},
	}, {
		name:  "negative tenant marker counts as seen but contributes no values",
		query: `{ai_tenant!="tenant-a"}`, username: "alice",
		want: QueryIntentResponse{
			AdminTypes: []string{controllers.KeyAITenant},
		},
	}, {
		name:  "regular query keeps tenant values",
		query: `{user_id="alice", ai_tenant=~"^(tenant-a|tenant-b)$"}`, username: "alice",
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				controllers.KeyAITenant: {Unknown: []string{"tenant-a", "tenant-b"}},
			},
			User: "alice",
		},
	}}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			intent := newTestIntent()
			ctx := token.WithUser(context.Background(), &token.UserContext{Username: tc.username})

			got, err := intent.Classify(ctx, tc.query)
			if err != nil {
				t.Fatalf("Classify() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Classify() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestClassifyUserMatchers(t *testing.T) {
	intent := newTestIntent()

	for _, tc := range []struct {
		query    string
		username string
		regular  bool
	}{
		{`{user_id="alice"}`, "alice", true},
		{`{user_id=~"alice"}`, "alice", true},
		{`{user_id=~"^(alice)$"}`, "alice", true},
		{`{user_id!="bob"}`, "alice", true},
		{`{user_id=~"alice|bob"}`, "alice", false},
		{`{user_id="bob"}`, "alice", false},
	} {
		ctx := token.WithUser(context.Background(), &token.UserContext{Username: tc.username})
		got, err := intent.Classify(ctx, tc.query)
		if err != nil {
			t.Fatalf("Classify(%q) error = %v", tc.query, err)
		}
		if (got.User != "") != tc.regular {
			t.Errorf("Classify(%q).User = %q, want regular = %v", tc.query, got.User, tc.regular)
		}
	}
}

type stubIntent struct {
	resp QueryIntentResponse
}

func (s stubIntent) Classify(ctx context.Context, values map[string]*matchers.MatcherResult) QueryIntentResponse {
	return s.resp
}

func TestCompositeMerges(t *testing.T) {
	tt := []struct {
		name string
		a    QueryIntentResponse
		b    QueryIntentResponse
		want QueryIntentResponse
	}{{
		name: "regular user and admin types are not mutually exclusive",
		a:    QueryIntentResponse{User: "alice"},
		b:    QueryIntentResponse{AdminTypes: []string{"b"}},
		want: QueryIntentResponse{User: "alice", AdminTypes: []string{"b"}},
	}, {
		name: "admin types concatenate in order",
		a:    QueryIntentResponse{AdminTypes: []string{"a"}},
		b:    QueryIntentResponse{AdminTypes: []string{"b"}},
		want: QueryIntentResponse{AdminTypes: []string{"a", "b"}},
	}, {
		name: "domains union across intents",
		a:    QueryIntentResponse{Domains: map[string]DomainResult{"a": {Unknown: []string{"v1"}}}},
		b:    QueryIntentResponse{Domains: map[string]DomainResult{"b": {Unknown: []string{"v2"}}}},
		want: QueryIntentResponse{
			Domains: map[string]DomainResult{
				"a": {Unknown: []string{"v1"}},
				"b": {Unknown: []string{"v2"}},
			},
		},
	}, {
		name: "user carries over from either intent",
		a:    QueryIntentResponse{},
		b:    QueryIntentResponse{User: "alice"},
		want: QueryIntentResponse{User: "alice"},
	}}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCompositeIntent(logql.Parser{}, nil, stubIntent{resp: tc.a}, stubIntent{resp: tc.b})
			got, err := c.Classify(context.Background(), `{job="api"}`)
			if err != nil {
				t.Fatalf("Classify() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Classify() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

type countingParser struct {
	parsers.QueryParser[parsers.Term]
	parses int
}

func (p *countingParser) Parse(query string) (*parsers.ParsedQuery[parsers.Term], error) {
	p.parses++
	return p.QueryParser.Parse(query)
}

func TestCompositeParsesOnce(t *testing.T) {
	parser := &countingParser{QueryParser: logql.Parser{}}
	user := matchers.NewUserMatcher[parsers.Term]()
	org := matchers.NewControllerMatcher[parsers.Term](controllers.NewOrganizationController())
	tenant := matchers.NewControllerMatcher[parsers.Term](controllers.NewAITenantController())
	c := NewCompositeIntent(parser,
		[]matchers.Matcher[parsers.Term]{user, org, tenant},
		NewTenancyIntent(user.Key(), org.Key(), tenant.Key()),
	)

	ctx := token.WithUser(context.Background(), &token.UserContext{Username: "alice"})
	_, err := c.Classify(ctx, `{user_id="alice", organization="org1", ai_tenant="tenant-a"}`)
	if err != nil {
		t.Fatalf("Classify() error = %v", err)
	}
	if parser.parses != 1 {
		t.Errorf("Parse calls = %d, want 1", parser.parses)
	}
}
