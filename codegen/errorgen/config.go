package main

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type ErrorKindConfig struct {
	Name        string `koanf:"name"`
	HTTPStatus  string `koanf:"http_status"`
	Description string `koanf:"description"`
}

type ErrorCodeConfig struct {
	Name         string `koanf:"name"`
	AppErrorName string `koanf:"app_error_name"`
	Kind         string `koanf:"kind"`
	Domain       string
	SourcePath   string
}

// loadErrorKindConfigs reads the error-kind YAML file into its raw configuration model.
func loadErrorKindConfigs(configPath string) ([]ErrorKindConfig, error) {
	k := koanf.New(".")
	if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load error kinds: %w", err)
	}

	var configs []ErrorKindConfig
	if err := k.Unmarshal("kinds", &configs); err != nil {
		return nil, fmt.Errorf("decode error kinds: %w", err)
	}
	return configs, nil
}

// loadErrorCodeConfigs reads every error-code YAML file in deterministic path order.
func loadErrorCodeConfigs(configDir string) ([]ErrorCodeConfig, error) {
	configPaths, err := filepath.Glob(filepath.Join(configDir, "err_code_*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("find error-code configs: %w", err)
	}
	sort.Strings(configPaths)

	var errorCodes []ErrorCodeConfig
	for _, configPath := range configPaths {
		k := koanf.New(".")
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("load error codes from %s: %w", configPath, err)
		}

		var configs []ErrorCodeConfig
		if err := k.Unmarshal("codes", &configs); err != nil {
			return nil, fmt.Errorf("decode error codes from %s: %w", configPath, err)
		}
		for index := range configs {
			configs[index].Domain = k.String("domain")
			configs[index].SourcePath = configPath
		}
		errorCodes = append(errorCodes, configs...)
	}

	return errorCodes, nil
}
