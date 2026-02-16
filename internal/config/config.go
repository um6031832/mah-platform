package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	AppParams AppParams      `json:"app_params"`
	Postgres  PostgresConfig `json:"postgres"`
	Redis     RedisParams    `json:"redis"`
	JWT       JWTParams      `json:"jwt"`
}

type AppParams struct {
	ServerName    string `json:"server_name"`
	Port          string `json:"port_run"`
	LogInfo       string `json:"log_info"`
	LogWarn       string `json:"log_warn"`
	LogError      string `json:"log_error"`
	LogMaxSize    int    `json:"log_max_size"`
	LogMaxBackups int    `json:"log_max_backups"`
	LogMaxAge     int    `json:"log_max_age"`
	LogCompress   bool   `json:"log_compress"`
}

type JWTParams struct {
	SecretKey      string `json:"secret_key"`
	ExpirationTime int    `json:"expiration_hours"`
}

type RedisParams struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

type PostgresConfig struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	Port     int    `json:"port"`
}

func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
