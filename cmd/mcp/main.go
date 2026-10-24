package main

import (
	"context"
	"fmt"
	"os"

	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
)

func main() {
	base := os.Getenv("CONVENE_BASE_URL")
	if base == "" {
		base = "http://localhost:8080/api/v1"
	}
	tools, err := mcp.Load(convenemcp.CatalogYAML)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client, err := mcp.NewClient(base, os.Getenv("CONVENE_SESSION"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "convene mcp ready, %d read tools\n", len(tools))
	if err := mcp.NewServer(client, tools).Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
