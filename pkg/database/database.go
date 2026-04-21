package database

import (
	"time"

	"github.com/yourname/go-fiber-template/config"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

const (
	maxOpenConns    = 25              // max simultaneous DB connections
	maxIdleConns    = 10              // connections kept alive when idle
	connMaxLifetime = 5 * time.Minute // recycle connections to avoid stale ones
	connMaxIdleTime = 1 * time.Minute
)

// Connect opens a Postgres connection with production-safe pool limits.
func Connect(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	gormLevel := gormLogger.Warn
	if cfg.AppEnv != "production" {
		gormLevel = gormLogger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DB.DSN()), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// ── Connection Pool ───────────────────────────────────────────────────────
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	log.Info("database connected",
		zap.String("host", cfg.DB.Host),
		zap.String("name", cfg.DB.Name),
		zap.Int("max_open_conns", maxOpenConns),
	)

	return db, nil
}

// Ping checks if the DB is reachable. Used by health check endpoint.
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
