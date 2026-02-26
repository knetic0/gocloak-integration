package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

const (
	configName = "config"
	configType = "yaml"
	configPath = "$PWD/config/"
)

type ApplicationConfig struct {
	KeycloakConfig KeycloakConfig `mapstructure:"keycloak" yaml:"keycloak"`
	ServerConfig   ServerConfig   `mapstructure:"server" yaml:"server"`
}

type KeycloakConfig struct {
	Realm         string `mapstructure:"realm" yaml:"realm"`
	AuthServerUrl string `mapstructure:"authServerUrl" yaml:"authServerUrl"`
	ClientId      string `mapstructure:"clientId" yaml:"clientId"`
}

type ServerConfig struct {
	Port string `mapstructure:"port" yaml:"port"`
}

func Read() *ApplicationConfig {
	env := os.Getenv("PROFILE")
	if strings.TrimSpace(env) == "" {
		env = "development"
	}

	viper.SetConfigName(configName)
	viper.SetConfigType(configType)
	viper.AddConfigPath(configPath)

	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	var config ApplicationConfig
	c := viper.Sub(env)
	if err := c.Unmarshal(&config); err != nil {
		panic(fmt.Errorf("fatal error unmarshalling config: %w", err))
	}
	return &config
}
