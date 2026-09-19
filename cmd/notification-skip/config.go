package main

import (
	"sync"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	"github.com/knadh/koanf/parsers/toml/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const notificationSkipConfigPath = "./config/notification-skip/config.toml"

type AppConfig struct {
	AMQP amqp.Config `koanf:"amqp"`
}

var loadConfigOnce = sync.OnceValues(loadAppConfig)

func GetAppConfig() (*AppConfig, error) {
	return loadConfigOnce()
}

func loadAppConfig() (*AppConfig, error) {
	k := koanf.New(".")
	if err := k.Load(file.Provider(notificationSkipConfigPath), toml.Parser()); err != nil {
		return nil, err
	}

	var cfg AppConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
