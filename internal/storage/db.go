package storage

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Metric struct {
	ID     int       `json:"id"`
	Device string    `json:"device"`
	Temp   float64   `json:"temp"`
	Ts     time.Time `json:"ts"`
}

func Connect() (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, err
	}

	fmt.Println("Connected to PostgreSQL!")
	return pool, nil
}

func CreateTestTable(pool *pgxpool.Pool) error {
	_, err := pool.Exec(context.Background(), `
	CREATE TABLE IF NOT EXISTS metrics (
		id SERIAL PRIMARY KEY,
		device TEXT,
		temp FLOAT,
		ts TIMESTAMP DEFAULT NOW()
	)
	`)
	return err
}

func InsertMetric(pool *pgxpool.Pool, m *Metric) error {
	return pool.QueryRow(context.Background(),
		`INSERT INTO metrics (device, temp) VALUES ($1, $2)
         RETURNING id, ts`,
		m.Device, m.Temp).Scan(&m.ID, &m.Ts)
}

func GetAllMetrics(pool *pgxpool.Pool) ([]Metric, error) {
	rows, err := pool.Query(context.Background(),
		`SELECT id, device, temp FROM metrics ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Metric
	for rows.Next() {
		var m Metric
		rows.Scan(&m.ID, &m.Device, &m.Temp)
		result = append(result, m)
	}
	return result, nil
}
