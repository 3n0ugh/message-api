package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Postgresql Postgresql `json:"postgresql"`
	Redis      Redis      `json:"redis"`
	Webhook    Webhook    `json:"webhook"`
}

type Postgresql struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

type Redis struct {
	Addr string `json:"addr"`
}

type Webhook struct {
	URL string `json:"url"`
}

func LoadConfig() (*Config, error) {
	var config Config

	jsonFile, err := os.ReadFile("./resource/postgresql.json")
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(jsonFile, &config.Postgresql)
	if err != nil {
		return nil, err
	}

	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		config.Redis.Addr = addr
	} else {
		config.Redis.Addr = "localhost:6379"
	}

	if url := os.Getenv("WEBHOOK_URL"); url != "" {
		config.Webhook.URL = url
	} else {
		config.Webhook.URL = "https://webhook.site/c3f13233-1ed4-429e-9649-8133b3b9c9cd"
	}

	return &config, nil
}

func (c *Config) GetPostgresqlDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Postgresql.Host, c.Postgresql.Port, c.Postgresql.User, c.Postgresql.Password, c.Postgresql.Database)
}

func (c *Config) GetRedisAddr() string {
	return c.Redis.Addr
}

func (c *Config) GetWebhookURL() string {
	return c.Webhook.URL
}
