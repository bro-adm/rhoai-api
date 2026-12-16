package queryintent

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/opendatahub/tenancy-api/internal/controllers"
	"github.com/opendatahub/tenancy-api/internal/intent"
	"github.com/opendatahub/tenancy-api/internal/matchers"
	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/parsers/logql"
	"github.com/opendatahub/tenancy-api/internal/token"
)

func newTestHandler() http.Handler {
	r := chi.NewRouter()
	NewLokiHandler(nil).Register(r)
	return r
}

func TestHandler(t *testing.T) {
	h := newTestHandler()

	for _, tc := range []struct {
		name     string
		user     *token.UserContext
		query    string
		status   int
		response string
	}{
		{
			name:     "no user context is unauthorized",
			query:    `{user_id="alice"}`,
			status:   http.StatusUnauthorized,
			response: `{"error":"unauthorized","exceptionCode":"AUTH_FAILURE","error_description":"authentication is required"}`,
		}, {
			name:     "invalid query is rejected",
			user:     &token.UserContext{Username: "alice"},
			query:    `{`,
			status:   http.StatusBadRequest,
			response: `{"error":"invalid query","exceptionCode":"INVALID_QUERY","error_description":"the query parameter is not a valid LogQL expression"}`,
		}, {
			name:     "valid query classifies",
			user:     &token.UserContext{Username: "alice"},
			query:    `{user_id="alice"}`,
			status:   http.StatusOK,
			response: `{"user":"alice"}`,
		}} {
		t.Run(tc.name, func(t *testing.T) {
			target := "/api/v1/query/intent?" + url.Values{QueryParam: {tc.query}}.Encode()
			req := httptest.NewRequest(http.MethodGet, target, nil)
			if tc.user != nil {
				req = req.WithContext(token.WithUser(req.Context(), tc.user))
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tc.status, rec.Body.String())
			}
			if body := strings.TrimRight(rec.Body.String(), "\n"); tc.response != "" && body != tc.response {
				t.Errorf("body = %s, want %s", body, tc.response)
			}
		})
	}
}

type failingController struct{}

func (failingController) Key() string { return controllers.KeyAITenant }

func (failingController) List(ctx context.Context) ([]string, error) {
	return nil, errors.New("list failed")
}

func TestHandlerMatcherError(t *testing.T) {
	parser := logql.Parser{}
	user := matchers.NewUserMatcher[parsers.Term]()
	org := matchers.NewControllerMatcher[parsers.Term](controllers.NewOrganizationController())
	tenant := matchers.NewControllerMatcher[parsers.Term](failingController{})
	i := intent.NewCompositeIntent(parser,
		[]matchers.Matcher[parsers.Term]{user, org, tenant},
		intent.NewTenancyIntent(user.Key(), org.Key(), tenant.Key()),
	)
	r := chi.NewRouter()
	NewHandler(i, nil).Register(r)

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/query/intent?"+url.Values{QueryParam: {`{ai_tenant="tenant-a"}`}}.Encode(), nil).
		WithContext(token.WithUser(context.Background(), &token.UserContext{Username: "alice"}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	want := `{"error":"internal error","exceptionCode":"INTERNAL_ERROR","error_description":"failed to evaluate query intent"}`
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if body := strings.TrimRight(rec.Body.String(), "\n"); body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestHandlerUsesRequestContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/query/intent?"+url.Values{QueryParam: {`{user_id="alice"}`}}.Encode(), nil).
		WithContext(token.WithUser(context.Background(), &token.UserContext{Username: "alice"}))

	rec := httptest.NewRecorder()
	newTestHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
