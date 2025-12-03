package storage

import (
	"log/slog"

	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Module = fx.Module("storage",
	fx.Provide(
		NewDB,
	),
)

func NewDB(logger *slog.Logger, config *DBConfig) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(config.DSN), &gorm.Config{})
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		return nil, err
	}

	logger.Info("database connected successfully")
	return db, nil
}

type DBConfig struct {
	DSN string
}
