package config

import "os"

type Config struct {
	DBURL       string
	KafkaBroker string
	HTTPPort    string
	KafkaTopic  string
}

func Load() *Config {
	return &Config{
		DBURL:       os.Getenv("DBURL"),
		KafkaBroker: os.Getenv("KAFKA_BROKER"),
		HTTPPort:    os.Getenv("HTTP_PORT"),
		KafkaTopic:  os.Getenv("KAFKA_TOPIC"),
	}
}
