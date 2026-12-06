package main

import (
	"fmt"
	"go/token"
	"regexp"
	"strings"
)

var errorNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type ErrorKind struct {
	Name         string
	ConstantName string
	HTTPStatus   string
	Description  string
}

type ErrorCode struct {
	Name             string
	ConstantName     string
	AppErrorName     string
	KindConstantName string
	Domain           string
}

type ErrorDomain struct {
	Name       string
	ErrorCodes []ErrorCode
}

type GenerationModel struct {
	ErrorKinds   []ErrorKind
	ErrorCodes   []ErrorCode
	ErrorDomains []ErrorDomain
}

// validateErrorKinds verifies error-kind configuration and creates render-ready kinds.
func validateErrorKinds(configs []ErrorKindConfig) ([]ErrorKind, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("no error kinds configured")
	}

	seenNames := make(map[string]struct{}, len(configs))
	errorKinds := make([]ErrorKind, 0, len(configs))
	for _, config := range configs {
		if !errorNamePattern.MatchString(config.Name) {
			return nil, fmt.Errorf("invalid error kind name %q", config.Name)
		}
		if _, exists := seenNames[config.Name]; exists {
			return nil, fmt.Errorf("duplicate error kind name %q", config.Name)
		}
		if config.HTTPStatus != "" && !strings.HasPrefix(config.HTTPStatus, "http.Status") {
			return nil, fmt.Errorf("invalid HTTP status %q for error kind %q", config.HTTPStatus, config.Name)
		}

		seenNames[config.Name] = struct{}{}
		errorKinds = append(errorKinds, ErrorKind{
			Name:         config.Name,
			ConstantName: "ERR_KIND_" + strings.ToUpper(config.Name),
			HTTPStatus:   config.HTTPStatus,
			Description:  config.Description,
		})
	}

	return errorKinds, nil
}

// validateErrorCodes verifies code configuration against known kinds and creates render-ready codes.
func validateErrorCodes(configs []ErrorCodeConfig, errorKinds []ErrorKind) ([]ErrorCode, error) {
	kindConstants := make(map[string]string, len(errorKinds))
	for _, errorKind := range errorKinds {
		kindConstants[errorKind.Name] = errorKind.ConstantName
	}

	seenNames := make(map[string]string, len(configs))
	errorCodes := make([]ErrorCode, 0, len(configs))
	for _, config := range configs {
		if !errorNamePattern.MatchString(config.Name) {
			return nil, fmt.Errorf("invalid error code name %q in %s", config.Name, config.SourcePath)
		}
		if config.Domain == "" {
			return nil, fmt.Errorf("missing domain for error code %q in %s", config.Name, config.SourcePath)
		}
		if firstPath, exists := seenNames[config.Name]; exists {
			return nil, fmt.Errorf("duplicate error code name %q in %s and %s", config.Name, firstPath, config.SourcePath)
		}
		if !token.IsIdentifier(config.AppErrorName) {
			return nil, fmt.Errorf("invalid app error name %q for error code %q in %s", config.AppErrorName, config.Name, config.SourcePath)
		}
		kindConstantName, exists := kindConstants[config.Kind]
		if !exists {
			return nil, fmt.Errorf("undefined error kind %q for error code %q in %s", config.Kind, config.Name, config.SourcePath)
		}

		seenNames[config.Name] = config.SourcePath
		errorCodes = append(errorCodes, ErrorCode{
			Name:             config.Name,
			ConstantName:     "ERR_CODE_" + strings.ToUpper(config.Name),
			AppErrorName:     config.AppErrorName,
			KindConstantName: kindConstantName,
			Domain:           config.Domain,
		})
	}

	return errorCodes, nil
}

// groupErrorCodes collects validated codes by domain while preserving config-file order.
func groupErrorCodes(errorCodes []ErrorCode) []ErrorDomain {
	domainIndexes := make(map[string]int)
	var domains []ErrorDomain
	for _, errorCode := range errorCodes {
		index, exists := domainIndexes[errorCode.Domain]
		if !exists {
			index = len(domains)
			domainIndexes[errorCode.Domain] = index
			domains = append(domains, ErrorDomain{Name: errorCode.Domain})
		}
		domains[index].ErrorCodes = append(domains[index].ErrorCodes, errorCode)
	}

	return domains
}
