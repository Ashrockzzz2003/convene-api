package pkg

import (
	"fmt"
	"os"
)

func getEnvOrPanic(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("environment variable %q is not set", key))
	}
	return value
}

func GetAppID() string {
	return getEnvOrPanic("APP_ID")
}

func GetEnv() string {
	return getEnvOrPanic("ENVIRONMENT")
}
