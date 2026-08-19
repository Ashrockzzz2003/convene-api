package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"sort"
	"strings"
	"text/template"

	"github.com/knadh/koanf/parsers/toml/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type RouteGen struct {
	Name   string
	Path   string
	Status string
}

type TemplateData struct {
	Routes []RouteGen
}

func loadRoutes(configPath string) ([]RouteGen, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider(configPath), toml.Parser()); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	services := k.StringMap("routes.services")
	routes := make([]RouteGen, 0, len(services))
	for name, state := range services {
		if strings.EqualFold(state, "DISABLED") {
			continue
		}
		routes = append(routes, RouteGen{
			Name:   name,
			Path:   "/" + name,
			Status: state,
		})
	}

	sort.Slice(routes, func(i, j int) bool {
		return routes[i].Name < routes[j].Name
	})
	return routes, nil
}

func loadTemplate(templatePath string) (*template.Template, error) {
	source, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("read template: %w", err)
	}

	tmpl, err := template.New("routes").Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}

	return tmpl, nil
}

func generate(templatePath string, data TemplateData) ([]byte, error) {
	tmpl, err := loadTemplate(templatePath)
	if err != nil {
		return nil, err
	}

	var gocodeBuf bytes.Buffer

	if err := tmpl.Execute(&gocodeBuf, data); err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}

	// Format the generated source code with gofmt style as the template can
	// have formatting issues
	gocode, err := format.Source(gocodeBuf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated src: %w\n\n%s", err, gocodeBuf.String())
	}

	return gocode, nil
}

func write(outputPath string, source []byte) error {
	// 0o664 is the octal notation for file perissions. It means rw-rw-r--
	if err := os.WriteFile(outputPath, source, 0o664); err != nil {
		return fmt.Errorf("write generated source: %w", err)
	}
	return nil
}

func GenerateRoutes(configPath, templatePath, outputPath string) error {
	routes, err := loadRoutes(configPath)
	if err != nil {
		return err
	}
	source, err := generate(templatePath, TemplateData{
		Routes: routes,
	})
	if err != nil {
		return err
	}

	if err := write(outputPath, source); err != nil {
		return err
	}
	return nil
}

func main() {
	configPath := flag.String("config", "./config/api/config.toml", "path to config")
	templatePath := flag.String("template", "./codegen/templates/route_tree.gen.go.tmpl", "path to routes template")
	outputPath := flag.String("output", "internal/api/routeTree.gen.go", "path to generated Go file")

	flag.Parse()

	if err := GenerateRoutes(*configPath, *templatePath, *outputPath); err != nil {
		log.Fatal(err)
	}
	log.Printf("generated %s", *outputPath)
}
