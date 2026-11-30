package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	// Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
}

type DatabaseConfig struct {
	Driver string `json:"driver"`
	DSN    string `json:"dsn"`
	// Database string `json:"database"`
}

func Save(cfg Config, fileName string) error {
	data, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return fmt.Errorf("Encoding config: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(fileName, data, 0600); err != nil {
		return fmt.Errorf("Writing config file: %w", err)
	}
	return nil
}

func Load(fileName string) (Config, error) {
	var cfg Config

	file, err := os.Open(fileName)
	if err != nil {
		return cfg, fmt.Errorf("Opening config file: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("Decoding config file: %w", err)
	}

	// if err := decoder.Decode(&struct{}{}); err != io.EOF {
	// 	if err == nil {
	// 		return Cfg, fmt.Errorf("Config file contains multiple JSON documents")
	// 	}
	// 	return Cfg, fmt.Errorf("Reading trailing config data: %w", err)
	// }

	return cfg, nil
}

func (c Config) Validate() error {
	return nil
}
