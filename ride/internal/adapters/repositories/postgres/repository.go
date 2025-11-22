package postgres

import (
	"database/sql"
	"fmt"
	"ride/internal/infrastructure/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type rideRepository struct {
	db *sql.DB
}

func ConnectDB(config *config.DB) (*sql.DB, error) {
	url := fmt.Sprintf("user=%s password=%s host=%s port=%s database=%s sslmode=disable",
		config.User, config.Password, config.Host, config.Port, config.Name,
	)

	db, err := sql.Open("pgx", url)
	if err != nil {
		return db, err
	}

	if err = db.Ping(); err != nil {
		return db, err
	}

	return db, nil
}

func NewRideRepository(db *sql.DB) *rideRepository {
	return &rideRepository{
		db: db,
	}
}
