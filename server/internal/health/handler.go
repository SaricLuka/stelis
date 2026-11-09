package health

import (
	"context"

	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/danielgtaylor/huma/v2"
)

type GetHealthOutput struct {
	Body struct {
		Version string `json:"stelis" doc:"Backend version"`
	}
}

func RegisterRoutes(api huma.API, version string) {
	huma.Get(api, "/health", func(ctx context.Context, _ *struct{}) (*GetHealthOutput, error) {
		output := &GetHealthOutput{}
		output.Body.Version = version

		return output, nil
	}, httpaccess.Public)
}
