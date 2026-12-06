package main

import (
	"flag"
	"log"
)

func main() {
	configPath := flag.String("config", "./config/api/config.toml", "path to config")
	templatePath := flag.String("template", "./devtools/codegen/templates/route_tree.gen.go.tmpl", "path to routes template")
	outputPath := flag.String("output", "internal/api/routeTree.gen.go", "path to generated Go file")

	flag.Parse()

	if err := GenerateRoutes(*configPath, *templatePath, *outputPath); err != nil {
		log.Fatal(err)
	}
	log.Printf("generated %s", *outputPath)
}
