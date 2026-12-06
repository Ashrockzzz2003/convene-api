// Package convenemcp embeds the read-only tool catalog the MCP server loads.
package convenemcp

import _ "embed"

// CatalogYAML is the staff GET catalog. The harness reads the same file from
// the repo; the binary embeds it so the working directory does not matter.
//
//go:embed catalog.yaml
var CatalogYAML []byte
