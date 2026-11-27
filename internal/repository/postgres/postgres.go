package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewDB() (*sql.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Максимум 10 одновременно открытых соединений.
	db.SetMaxOpenConns(10)

	// Сохраняем до 10 соединений для повторного использования.
	db.SetMaxIdleConns(10)

	// Максимальное время жизни соединения.
	db.SetConnMaxLifetime(30 * time.Minute)

	// Закрываем соединения, простаивающие более 5 минут.
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Проверяем доступность PostgreSQL.
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}
