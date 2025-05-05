package server

import "github.com/spf13/viper"

type Config struct {
	HttpServerPort int
	MetricsPort    int
}

func NewConfig() *Config {
	return &Config{
		HttpServerPort: viper.GetInt("APP_API_HTTP_PORT"),
		MetricsPort:    viper.GetInt("APP_METRICS_HTTP_PORT"),
	}
}
