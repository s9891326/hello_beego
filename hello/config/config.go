package config

import "os"

var Conf *Config

type Config struct {
	DBHost       string
	DBPort       string
	DBUser       string
	DBPass       string
	DBName       string
	ReceiverHost string
	Port         string
	Driver       string
}

func init() {
	Conf = &Config{
		DBHost:       getEnv("DB_HOST", "127.0.0.1"),
		DBPort:       getEnv("DB_PORT", "8861"),
		DBUser:       getEnv("DB_USER", "pgroot"),
		DBPass:       getEnv("DB_PASS", "pg_root"),
		DBName:       getEnv("DB_NAME", "beego"),
		ReceiverHost: getEnv("RECEIVER_HOST", "0.0.0.0"),
		Port:         getEnv("PORT", "8850"),
		Driver:       getEnv("DRIVER", "postgres"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
