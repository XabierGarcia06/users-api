package config

import (
	"fmt"
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func Load() (*Config, error) {
	host, err := getRequired("DB_HOST")
	if err != nil {
		return nil, err
	}
	port, err := getRequired("DB_PORT")
	if err != nil {
		return nil, err
	}
	user, err := getRequired("DB_USER")
	if err != nil {
		return nil, err
	}
	password, err := getRequired("DB_PASSWORD")
	if err != nil {
		return nil, err
	}
	name, err := getRequired("DB_NAME")
	if err != nil {
		return nil, err
	}

	return &Config{
		DBHost:     host,
		DBPort:     port,
		DBUser:     user,
		DBPassword: password,
		DBName:     name,
	}, nil

}

func getRequired(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("missing required environment variable: %s", key)
	}
	return value, nil
}
