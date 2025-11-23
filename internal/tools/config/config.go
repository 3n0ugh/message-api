package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/pkg/errors"
)

type Config struct {
	Postgresql Postgresql `json:"postgresql"`
	Redis      Redis      `json:"redis"`
	Webhook    Webhook    `json:"webhook"`
	Scheduler  Scheduler  `json:"scheduler"`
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

type Scheduler struct {
	BatchSize int `json:"batch_size"`
	Interval  int `json:"interval_minutes"`
}

func LoadConfig() (*Config, error) {
	var config Config

	appConfigFile, err := os.ReadFile("./resource/application.json")
	if err != nil {
		return nil, errors.Wrap(err, "reading application config file")
	}

	err = json.Unmarshal(appConfigFile, &config)
	if err != nil {
		return nil, errors.Wrap(err, "unmarshaling application config")
	}

	postgresqlConfigFile, err := os.ReadFile("./resource/postgresql.json")
	if err != nil {
		return nil, errors.Wrap(err, "reading postgresql config file")
	}

	err = json.Unmarshal(postgresqlConfigFile, &config.Postgresql)
	if err != nil {
		return nil, errors.Wrap(err, "unmarshaling postgresql config")
	}

	if err := config.Validate(); err != nil {
		return nil, errors.Wrap(err, "config validation")
	}

	return &config, nil
}

func (c *Config) Validate() error {
	if c.Postgresql.Host == "" {
		return errors.New("postgresql host is required")
	}

	if c.Postgresql.Port <= 0 || c.Postgresql.Port > 65535 {
		return errors.New("postgresql port must be between 1 and 65535")
	}

	if c.Postgresql.User == "" {
		return errors.New("postgresql user is required")
	}

	if c.Postgresql.Database == "" {
		return errors.New("postgresql database is required")
	}

	if c.Redis.Addr == "" {
		return errors.New("redis address is required")
	}

	if c.Webhook.URL == "" {
		return errors.New("webhook URL is required")
	}

	if c.Scheduler.BatchSize <= 0 {
		return errors.New("batch size must be greater than 0")
	}

	if c.Scheduler.Interval <= 0 {
		return errors.New("interval must be greater than 0")
	}

	return nil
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

func (c *Config) GetBatchSize() int {
	return c.Scheduler.BatchSize
}

func (c *Config) GetInterval() time.Duration {
	return time.Duration(c.Scheduler.Interval) * time.Minute
}
