package db

import (
	"errors"
	"os"
	"prometheus/types"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

func InitDB() (*gorm.DB, error) {
	if os.Getenv("SQLCONNECTION") == "" {
		return nil, errors.New("db connection url is empty")
	}

	// logger := logger.New(
	// 	logrus.NewWriter(),
	// 	logger.Config{
	// 		SlowThreshold: time.Millisecond,
	// 		LogLevel:      logger.Warn,
	// 		Colorful:      true,
	// 	},
	// )

	db, err := gorm.Open(postgres.Open(os.Getenv("SQLCONNECTION")), &gorm.Config{
		// Logger: logger
	})
	if err != nil {
		return nil, err
	}

	if err := db.Use(tracing.NewPlugin()); err != nil {
		return nil, err
	}

	db.AutoMigrate(&types.User{})

	return db, nil
}
