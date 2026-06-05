package telemetry

import (
	"context"
	"telemetry-engine/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type telemetryDataDTO struct {
	ID string `db:"id"`
	DeviceID string `db:"device_id"`
	Temperature float64 `db:"temperature"`
	Humidity float64 `db:"humidity"`
	Timestamp time.Time `db:"ts"`
}

type Repository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) Create(
		ctx context.Context, 
		device_id string, 
		temperature float64,
		humidity float64,
		timestamp time.Time,
	) (*domain.SensorData, error) {
		id := uuid.New().String()
		_, err := r.db.ExecContext(
			ctx,
			`INSERT INTO telemetry(id, device_id, temperature, humidity, ts) 
			VALUES($1, $2, $3, $4, $5)`,
			id, device_id, temperature, humidity, timestamp,
		)
		if err != nil {
			return nil, err
		}
		return &domain.SensorData{
			DeviceID: device_id,
			Temperature: temperature,
			Humidity: humidity,
			Timestamp: timestamp,
		}, nil
	}