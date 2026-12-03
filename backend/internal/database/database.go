package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/Theunknown43/FitZoneManager/internal/config"
	mysqlDriver "github.com/Theunknown43/FitZoneManager/internal/database/mysql"
	"github.com/go-sql-driver/mysql"
)

func Open(ctx context.Context, cfg config.DatabaseConfig) (*sql.DB, error) {
	if cfg.Driver != "mysql" && cfg.Driver != "mariadb" {
		return nil, fmt.Errorf("[ERROR] Unsupported database driver: %s", cfg.Driver)
	}

	DSN := ""
	if strings.ToLower(cfg.Driver) == "mysql" {
		DSN = mysqlDSN(cfg)
	}

	db, err := mysqlDriver.Open(DSN)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Opening database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("[ERROR] Connecting to database: %w", err)
	}
	return db, nil
}

func mysqlDSN(cfg config.DatabaseConfig) string {
	return (&mysql.Config{
		User:                 cfg.User,
		Passwd:               cfg.Password,
		Net:                  cfg.Protocol,
		Addr:                 net.JoinHostPort(cfg.Host, cfg.GetDatabasePortString()),
		DBName:               cfg.Database,
		ParseTime:            cfg.ParseTime,
		AllowNativePasswords: true,
	}).FormatDSN()
}
