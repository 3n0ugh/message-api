package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Postgresql Postgresql `json:"postgresql"`
}

type Postgresql struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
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

	return &config, nil
}

func (c *Config) GetPostgresqlDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Postgresql.Host, c.Postgresql.Port, c.Postgresql.User, c.Postgresql.Password, c.Postgresql.Database)
}
