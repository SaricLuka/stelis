package httpserver

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/danielgtaylor/huma/v2"
)

type sessionAuthenticator interface {
	Authenticate(context.Context, string) (models.Principal, error)
}

// configureSessionAuth protects operations by default. Public operations opt out
// by declaring an explicitly empty Security list, matching OpenAPI semantics.
func configureSessionAuth(api huma.API, service sessionAuthenticator) {
	api.OpenAPI().Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "http", Scheme: "bearer", Description: "Session token returned by login."},
	}
	api.OpenAPI().Security = []map[string][]string{{"session": {}}}
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		if security := ctx.Operation().Security; security != nil && len(security) == 0 {
			next(ctx)
			return
		}
		scheme, token, ok := strings.Cut(ctx.Header("Authorization"), " ")
		token = strings.TrimLeft(token, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t\r\n") {
			ctx.SetHeader("WWW-Authenticate", "Bearer")
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "A bearer session token is required.")
			return
		}
		principal, err := service.Authenticate(ctx.Context(), token)
		if errors.Is(err, auth.ErrInvalidSession) {
			ctx.SetHeader("WWW-Authenticate", "Bearer")
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Invalid or expired session.")
			return
		}
		if err != nil {
			serror.Log(err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "Unable to authenticate session.")
			return
		}
		if !httpaccess.AllowsRole(ctx.Operation(), principal.Role) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "Insufficient permissions.")
			return
		}
		next(huma.WithContext(ctx, auth.WithPrincipal(ctx.Context(), principal)))
	})
}
