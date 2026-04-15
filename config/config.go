package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	Port int `yaml:"port"`
}

type Route struct {
	Path       string            `yaml:"path"`
	Target     string            `yaml:"target"`
	Middleware *MiddlewareConfig `yaml:"middleware"`
}

type Config struct {
	Server ServerConfig `yaml:"server"`
	Routes []Route      `yaml:"routes"`
}

type MiddlewareConfig struct {
	RateLimit *RateLimitConfig `yaml:"rate_limit"`
	Logging   *LoggingConfig   `yaml:"logging"`
	Auth      *AuthConfig      `yaml:"auth"`
}

type AuthConfig struct {
	SecretEnv string `yaml:"secret_env"`
	Algorithm string `yaml:"algorithm"`
}

type LoggingConfig struct {
	IsEnabled bool `yaml:"enabled"`
}

type RateLimitConfig struct {
	Request          int `yaml:"requests"`
	DurationInMinute int `yaml:"duration_in_minute"`
}

func NewConfig(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Error occured during reading file \n Error : %v", err)
	}
	config := Config{}
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatalf("Error occured during unmarshalling the raw data \n Error : %v", err)
	}
	return &config
}
