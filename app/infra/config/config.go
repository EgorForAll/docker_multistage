package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppName string
	Http    Http
	Redis   *Redis
}

type Redis struct {
	Url  string
	Port string
	Pass string
}

type Http struct {
	Port         string
	ReadTimeout  int
	IdleTimeout  int
	WriteTimeout int
}

func getEnv(key string) (string, error) {
	val := os.Getenv(key)
	if val == "" {
		return "", fmt.Errorf("%s not found", key)
	}
	return val, nil
}

func getEnvInt(key string) (int, error) {
	val, err := getEnv(key)
	if err != nil {
		return 0, err
	}

	parsed, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("%s is not a valid integer: %w", key, err)
	}
	return parsed, nil
}

func InitConfig() (*Config, error) {
	appName, err := getEnv("APP_NAME")
	if err != nil {
		return nil, fmt.Errorf("failed to load variables: %w", err)
	}

	http, err := initHttp()
	if err != nil {
		return nil, fmt.Errorf("failed to load variables: %w", err)
	}

	redis, err := initRedis()
	if err != nil {
		return nil, fmt.Errorf("failed to load variables: %w", err)
	}

	return &Config{
		AppName: appName,
		Http:    *http,
		Redis:   redis,
	}, nil
}

func initHttp() (*Http, error) {
	port, err := getEnv("HTTP_PORT")
	if err != nil {
		return nil, err
	}

	readTimeout, err := getEnvInt("READ_TIMEOUT")
	if err != nil {
		return nil, err
	}

	idleTimeout, err := getEnvInt("IDLE_TIMEOUT")
	if err != nil {
		return nil, err
	}

	writeTimeout, err := getEnvInt("WRITE_TIMEOUT")
	if err != nil {
		return nil, err
	}

	return &Http{
		Port:         port,
		ReadTimeout:  readTimeout,
		IdleTimeout:  idleTimeout,
		WriteTimeout: writeTimeout,
	}, nil
}

func initRedis() (*Redis, error) {
	url, err := getEnv("REDIS_URL")
	if err != nil {
		return nil, err
	}

	port, err := getEnv("REDIS_PORT")
	if err != nil {
		return nil, err
	}

	pass := os.Getenv("REDIS_PASSWORD")

	return &Redis{
		Url:  url,
		Port: port,
		Pass: pass,
	}, nil
}
