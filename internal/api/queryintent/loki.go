package queryintent

import (
	"log/slog"

	"github.com/opendatahub/tenancy-api/internal/controllers"
	"github.com/opendatahub/tenancy-api/internal/intent"
	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/parsers/logql"
)

// NewLokiHandler bootstraps the LogQL query-intent pipeline: the parser,
// the matchers and the domain controllers behind them.
func NewLokiHandler(logger *slog.Logger) *Handler {
	parser := logql.Parser{}
	user := matchers.NewUserMatcher[parsers.Term]()
	org := matchers.NewControllerMatcher[parsers.Term](controllers.NewOrganizationController())
	tenant := matchers.NewControllerMatcher[parsers.Term](controllers.NewAITenantController())
	i := intent.NewCompositeIntent(parser,
		[]matchers.Matcher[parsers.Term]{user, org, tenant},
		intent.NewTenancyIntent(user.Key(), org.Key(), tenant.Key()),
	)
	return NewHandler(i, logger)
}
