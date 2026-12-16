package intent

import (
	"context"

	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/token"
)

type TenancyIntent struct {
	userKey   string
	orgKey    string
	tenantKey string
}

func NewTenancyIntent(userKey, orgKey, tenantKey string) *TenancyIntent {
	return &TenancyIntent{userKey: userKey, orgKey: orgKey, tenantKey: tenantKey}
}

func (i *TenancyIntent) Classify(ctx context.Context, values map[string]*matchers.MatcherResult) QueryIntentResponse {
	resp := QueryIntentResponse{}
	var regular bool
	for _, key := range []string{i.userKey, i.orgKey, i.tenantKey} {
		res, ok := values[key]
		if !ok {
			continue
		}
		switch key {
		case i.userKey:
			if res.IsFullyMatched() {
				regular = true
				if user := token.UserFromContext(ctx); user != nil {
					resp.User = user.Username
				}
				continue
			}
			resp.Domains = domainEntry(resp.Domains, key, res)
		case i.orgKey:
			resp.Domains = domainEntry(resp.Domains, key, res)
			if !regular && len(res.Matched)+len(res.Unknown) == 1 {
				resp.AdminTypes = append(resp.AdminTypes, key)
			}
		case i.tenantKey:
			resp.Domains = domainEntry(resp.Domains, key, res)
			if !regular {
				resp.AdminTypes = append(resp.AdminTypes, key)
			}
		}
	}
	return resp
}

func domainEntry(domains map[string]DomainResult, key string, res *matchers.MatcherResult) map[string]DomainResult {
	if res == nil || (res.Matched == nil && res.Unknown == nil) {
		return domains
	}
	if domains == nil {
		domains = map[string]DomainResult{}
	}
	domains[key] = DomainResult{Matched: res.Matched, Unknown: res.Unknown}
	return domains
}
