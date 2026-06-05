package createtelemetry

import (
	"context"
	"telemetry-engine/internal/domain"
	"time"
)

type telemetryCreator interface {
	Create(
		ctx context.Context, 
		device_id string, 
		temperature float64,
		humidity float64,
		timestamp time.Time,
	) (*domain.SensorData, error)
}

type UseCase struct{
	repo telemetryCreator
}

func NewUseCase(repo telemetryCreator) *UseCase {
	return &UseCase{repo}
}

type Request struct {
	DeviceId string
	Temperature float64
	Humidity float64
	Timestamp time.Time
}

type Response struct {
	SensorData *domain.SensorData
}

func(uc *UseCase) Handle(ctx context.Context, req Request) (Response, error) {
	sd, err := uc.repo.Create(ctx, req.DeviceId, req.Temperature, req.Humidity, req.Timestamp)
	if err != nil {
		return Response{}, err
	}

	return Response{sd}, nil
}