package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fc_api_go/internal/app"
	"fc_api_go/internal/config"
	"fc_api_go/internal/core"
)

func main() {
	engine := app.New()
	port := config.GetListenPort()
	host := "0.0.0.0"

	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", host, port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	core.GetLogger("app").Info("Server started", map[string]any{
		"type": "startup",
		"host": host,
		"port": port,
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		core.GetLogger("app").Info("Server stopping", map[string]any{
			"type":   "shutdown",
			"signal": sig.String(),
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			core.GetLogger("error").Error("Server shutdown failed", map[string]any{"error": err})
			os.Exit(1)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			core.GetLogger("error").Error("Server failed", map[string]any{"error": err})
			os.Exit(1)
		}
	}
}
