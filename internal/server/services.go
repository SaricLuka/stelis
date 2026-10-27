package server

import "github.com/SaricLuka/stelis/internal/auth"

type services struct {
	auth *auth.Service
}

func newServices(repos repositories) services {
	return services{
		auth: auth.NewService(repos.auth),
	}
}
