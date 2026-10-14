package server

import (
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/SaricLuka/stelis/internal/config"
)

func Run(settings config.ServerConfig) error {
	address := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	slog.Info("Starting server", "address", address)
	return http.ListenAndServe(address, http.NewServeMux())
}
