package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Secret   SecretConfig   `json:"secret"`
}

type SecretConfig struct {
	SecretCode string `json:"secretCode"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type DatabaseConfig struct {
	Dsn string `json:"dsn"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	}

	var Cfg Config

	err = yaml.Unmarshal(data, &Cfg)
	if err != nil {
		panic(err)
	}

	return &Cfg, nil
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%s", s.Host, s.Port)
}
