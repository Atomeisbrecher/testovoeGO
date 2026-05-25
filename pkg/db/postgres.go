package postgres

import (
	"fmt"
	"testovoe/config"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//Использовать PostgreSQL.

const (
	maxOpenConns    = 60
	connMaxLifetime = 120
	maxIdleConns    = 30
	connMaxIdleTime = 20
)

// Return new Postgresql db instance
func NewPsqlDB(c *config.Config) (*gorm.DB, error) {
	dataSourceName := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		c.Postgres.DBHost,
		c.Postgres.DBUser,
		c.Postgres.DBPass,
		c.Postgres.DBName,
		c.Postgres.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dataSourceName))
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime * time.Second)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime * time.Second)
	if err = sqlDB.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
