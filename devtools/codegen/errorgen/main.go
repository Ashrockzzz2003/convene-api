package main

import (
	"flag"
	"log"
)

// main parses generator options, runs generation, and reports the output paths.
func main() {
	kindConfigPath := flag.String("kind-config", "./config/errors/err_kind.yaml", "path to error-kind YAML")
	codeConfigDir := flag.String("code-config-dir", "./config/errors", "directory containing err_code_*.yaml files")
	errKindTemplatePath := flag.String("kind-template", "./devtools/codegen/templates/cust_err_kind.gen.go.tmpl", "path to error-kind template")
	errCodeTemplatePath := flag.String("code-template", "./devtools/codegen/templates/cust_err_code.gen.go.tmpl", "path to error-code template")
	errTemplatePath := flag.String("errors-template", "./devtools/codegen/templates/cust_err.gen.go.tmpl", "path to custom-errors template")

	kindOutputPath := flag.String("kind-output", "./internal/custerr/cust_err_kind.gen.go", "path to generated error-kind file")
	codeOutputPath := flag.String("code-output", "./internal/custerr/cust_err_code.gen.go", "path to generated error-code file")
	errorsOutputPath := flag.String("errors-output", "./internal/custerr/cust_err.gen.go", "path to generated custom-errors file")

	flag.Parse()

	options := GenerateOptions{
		KindConfigPath:     *kindConfigPath,
		CodeConfigDir:      *codeConfigDir,
		KindTemplatePath:   *errKindTemplatePath,
		CodeTemplatePath:   *errCodeTemplatePath,
		ErrorsTemplatePath: *errTemplatePath,
		KindOutputPath:     *kindOutputPath,
		CodeOutputPath:     *codeOutputPath,
		ErrorsOutputPath:   *errorsOutputPath,
	}
	if err := Generate(options); err != nil {
		log.Fatal(err)
	}
	log.Printf("generated %s, %s, and %s", options.KindOutputPath, options.CodeOutputPath, options.ErrorsOutputPath)
}
