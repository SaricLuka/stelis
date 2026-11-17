package httpserver

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/server/internal/config"
)

func TestRunCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, config.ServerConfig{Host: "127.0.0.1", Port: 0}, "test", nil, nil, nil, nil)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}

func TestRunListenerFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	if err := Run(context.Background(), config.ServerConfig{Host: "127.0.0.1", Port: port}, "test", nil, nil, nil, nil); err == nil {
		t.Fatal("expected an error for an occupied port")
	}
}
