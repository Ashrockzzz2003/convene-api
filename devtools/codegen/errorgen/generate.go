package main

type GenerateOptions struct {
	KindConfigPath     string
	CodeConfigDir      string
	KindTemplatePath   string
	CodeTemplatePath   string
	ErrorsTemplatePath string
	KindOutputPath     string
	CodeOutputPath     string
	ErrorsOutputPath   string
}

// Generate loads, validates, renders, and writes every custom-error output file.
func Generate(options GenerateOptions) error {
	kindConfigs, err := loadErrorKindConfigs(options.KindConfigPath)
	if err != nil {
		return err
	}
	errorKinds, err := validateErrorKinds(kindConfigs)
	if err != nil {
		return err
	}

	codeConfigs, err := loadErrorCodeConfigs(options.CodeConfigDir)
	if err != nil {
		return err
	}
	errorCodes, err := validateErrorCodes(codeConfigs, errorKinds)
	if err != nil {
		return err
	}

	model := GenerationModel{
		ErrorKinds:   errorKinds,
		ErrorCodes:   errorCodes,
		ErrorDomains: groupErrorCodes(errorCodes),
	}
	files, err := renderAll(model, []RenderTarget{
		{TemplatePath: options.KindTemplatePath, OutputPath: options.KindOutputPath},
		{TemplatePath: options.CodeTemplatePath, OutputPath: options.CodeOutputPath},
		{TemplatePath: options.ErrorsTemplatePath, OutputPath: options.ErrorsOutputPath},
	})
	if err != nil {
		return err
	}

	return writeAll(files)
}
