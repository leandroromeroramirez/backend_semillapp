package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLDB envuelve el pool de conexiones a MySQL/MariaDB.
type MySQLDB struct {
	DB *sql.DB
}

// NewMySQLDB crea un nuevo pool de conexiones y verifica la disponibilidad de la base de datos.
func NewMySQLDB(ctx context.Context, dbURL string) (*MySQLDB, error) {
	if dbURL == "" {
		return nil, fmt.Errorf("database URL cannot be empty")
	}

	db, err := sql.Open("mysql", dbURL)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	// Tiempos de espera estándar para un backend
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(15 * time.Minute)

	// Verificar que la conexión sea efectiva
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	return &MySQLDB{DB: db}, nil
}

// Close finaliza todas las conexiones del pool.
func (db *MySQLDB) Close() {
	if db.DB != nil {
		db.DB.Close()
	}
}
