package bootstrap

import (
	"log"

	"github.com/spf13/viper"
)

type Env struct {
	AppMode    string `mapstructure:"APP_MODE" json:"app_mode"`
	AppVersion string `mapstructure:"APP_VERSION" json:"app_version"`
	AppName    string `mapstructure:"APP_NAME" json:"app_name"`
}

func SetDefaults() {
	viper.SetDefault("APP_MODE", "prod")
}

func NewEnv() *Env {
	env := Env{}
	viper.SetConfigFile(".env.dist")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Can't find the file .env : ", err)
	}

	err = viper.Unmarshal(&env)
	if err != nil {
		log.Fatal("Environment can't be loaded: ", err)
	}

	return &env
}
