package httpserver

import (
	"context"
	"net/http"

	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func registerBrowser(api huma.API) {
	// ServeMux treats a trailing slash as a subtree and redirects /web to /web/.
	files := http.StripPrefix("/web/", http.FileServer(http.Dir("dist/frontend/web")))
	huma.Get(api, "/web/", func(context.Context, *struct{}) (*huma.StreamResponse, error) {
		output := &huma.StreamResponse{}
		output.Body = func(ctx huma.Context) {
			r, w := humago.Unwrap(ctx)
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r)
		}
		return output, nil
	}, func(op *huma.Operation) {
		op.Summary = "Open the Stelis browser frontend"
		op.Responses = map[string]*huma.Response{"200": {Content: map[string]*huma.MediaType{"text/html": {}}}}
	}, huma.OperationTags("Web"), httpaccess.Public)
}
