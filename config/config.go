package config

import (
	"CRMSystem/pkg/postgres"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Postgres postgres.Config `yaml:"POSTGRES" env:"POSTGRES"`

	RESTHost string `yaml:"REST_HOST" env:"REST_HOST" env-default:"localhost"`
	RESTPort int    `yaml:"REST_PORT" env:"REST_PORT" env-default:"8080"`
}

func New() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig("./config/config.yaml", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
