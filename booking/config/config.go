package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Redis                  RedisConfig            `yaml:"redis"`
	Kafka                  KafkaConfig            `yaml:"kafka"`
	Database               DatabaseConfig         `yaml:"database"`
	Server                 ServerConfig           `yaml:"server"`
	Clients                ClientsConfig          `yaml:"clients"`
	BookingServiceSettings BookingServiceSettings `yaml:"BookingServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type ServerConfig struct {
	HTTPPort int `yaml:"http_port"`
	GRPCPort int `yaml:"grpc_port"`
}

type ClientsConfig struct {
	CatalogAddr string `yaml:"catalog_addr"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	DB   int    `yaml:"db"`
}

type KafkaConfig struct {
	Host                 string `yaml:"host"`
	Port                 int    `yaml:"port"`
	TicketEventTopicName string `yaml:"ticket_event_topic_name"`
}

type BookingServiceSettings struct {
	LockTTL                   time.Duration `yaml:"lockTTL"`
	MaxTicketsPerUserPerEvent int           `yaml:"maxTicketsPerUserPerEvent"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
