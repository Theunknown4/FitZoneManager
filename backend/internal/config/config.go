package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
}

type DatabaseConfig struct {
	Host      string `json:"host"`
	Port      uint16 `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Protocol  string `json:"protocol"`
	Driver    string `json:"driver"`
	ParseTime bool   `json:"parseTime"`
	Database  string `json:"database"`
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

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return cfg, fmt.Errorf("config file contains multiple JSON documents")
		}
		return cfg, fmt.Errorf("reading trailing config data: %w", err)
	}

	return cfg, nil
}

func (c Config) Validate() error {

	if strings.TrimSpace(c.Server.Host) == "" {
		return fmt.Errorf("server host is required")
	}
	if c.Server.Port == 0 {
		return fmt.Errorf("server port must be greater than zero")
	}
	if strings.TrimSpace(c.Database.Driver) == "" {
		return fmt.Errorf("database driver is required")
	}
	if driver := strings.ToLower(strings.TrimSpace(c.Database.Driver)); driver != "mysql" && driver != "mariadb" {
		return fmt.Errorf("unsupported database driver: %s", c.Database.Driver)
	}
	if strings.TrimSpace(c.Database.Host) == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Port == 0 {
		return fmt.Errorf("database port must be greater than zero")
	}
	if strings.TrimSpace(c.Database.User) == "" {
		return fmt.Errorf("database user is required")
	}
	if strings.TrimSpace(c.Database.Database) == "" {
		return fmt.Errorf("database name is required")
	}
	if protocol := strings.ToLower(strings.TrimSpace(c.Database.Protocol)); protocol != "tcp" {
		return fmt.Errorf("unsupported database protocol: %s", c.Database.Protocol)
	}
	return nil
}

// -------------- SERVER ------------
func (c ServerConfig) GetServerHost() string       { return c.Host }
func (c ServerConfig) GetServerPortString() string { return strconv.Itoa(int(c.Port)) }
func (c ServerConfig) GetServerPortInt() uint16    { return c.Port }

// -------------- DATABASE --------------
func (c DatabaseConfig) GetDatabaseHost() string       { return c.Host }
func (c DatabaseConfig) GetDatabasePortString() string { return strconv.Itoa(int(c.Port)) }
func (c DatabaseConfig) GetDatabasePort() uint16       { return c.Port }
func (c DatabaseConfig) GetDatabaseUser() string       { return c.User }
func (c DatabaseConfig) GetDatabasePassword() string   { return c.Password }
func (c DatabaseConfig) GetDatabaseProtocol() string   { return c.Protocol }
func (c DatabaseConfig) GetDatabaseDriver() string     { return c.Driver }
func (c DatabaseConfig) GetDatabaseParseTime() bool    { return c.ParseTime }
func (c DatabaseConfig) GetDatabaseName() string       { return c.Database }
