package health

import (
	"context"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/danielgtaylor/huma/v2"
)

type GetHealthOutput struct {
	Body struct {
		contracts.Health
	}
}

func RegisterRoutes(api huma.API, version string) {
	huma.Get(api, "/health", func(ctx context.Context, _ *struct{}) (*GetHealthOutput, error) {
		output := &GetHealthOutput{}
		output.Body.Version = version

		return output, nil
	}, func(op *huma.Operation) { op.Summary = "Check server health and version" }, huma.OperationTags("Health"), httpaccess.Public)
}
