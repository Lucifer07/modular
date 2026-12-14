package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v2"
)

type Params struct {
	EnvFile    string
	ConfigFile string
}

type Config struct {
	App      AppConfig      `yaml:"app"`
	HTTP     HTTPConfig     `yaml:"http"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
}

type AppConfig struct {
	Name string `yaml:"name"`
	Env  string `yaml:"env"`
}

type HTTPConfig struct {
	Host string `yaml:"host"`
}

type GRPCConfig struct {
	Enabled bool   `yaml:"enabled"`
	Host    string `yaml:"host"`
}

type DatabaseConfig struct {
	DSN          string `yaml:"dsn"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type RedisConfig struct {
	Addr string `yaml:"addr"`
}

func Default() *Config {
	return &Config{
		App:  AppConfig{Name: "modular", Env: "development"},
		HTTP: HTTPConfig{Host: ":8080"},
		GRPC: GRPCConfig{Enabled: false, Host: ":9090"},
	}
}

func Load(params Params) (*Config, error) {
	if params.EnvFile != "" {
		_ = godotenv.Load(params.EnvFile)
	}

	if params.ConfigFile == "" {
		return Default(), nil
	}

	raw, err := os.ReadFile(params.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("read config file %s: %w", params.ConfigFile, err)
	}

	expanded := os.ExpandEnv(string(raw))
	cfg := Default()
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parse config yaml: %w", err)
	}

	return cfg, nil
}
