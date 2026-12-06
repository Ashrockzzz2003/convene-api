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

	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
)

func main() {
	base := os.Getenv("CONVENE_BASE_URL")
	if base == "" {
		base = "http://127.0.0.1:8080/api/v1"
	}
	addr := os.Getenv("CONVENE_MCP_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	tools, err := mcp.Load(convenemcp.CatalogYAML)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	handler, err := mcp.NewHTTP(base, os.Getenv("CONVENE_SESSION"), tools)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	fmt.Fprintf(os.Stderr, "convene mcp http %s/mcp (%d read tools, api %s)\n", addr, len(tools), base)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
