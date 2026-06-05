package domain

import "time"

type SensorData struct {
	DeviceID string
	Temperature float64
	Humidity float64
	Timestamp time.Time
}