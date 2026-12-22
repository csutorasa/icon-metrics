package memory

import (
	"github.com/csutorasa/icon-metrics/internal/metrics"
)

func NewInMemoryMetrics() *metrics.Metrics {
	return &metrics.Metrics{
		Connected:             NewInMemorySystemMetric(),
		WaterTemperature:      NewInMemorySystemMetric(),
		ExternalTemperature:   NewInMemorySystemMetric(),
		Heating:               NewInMemorySystemMetric(),
		Eco:                   NewInMemorySystemMetric(),
		RoomConnected:         NewInMemoryRoomMetric(),
		RoomTemperature:       NewInMemoryRoomMetric(),
		RoomDewTemperature:    NewInMemoryRoomMetric(),
		RoomTargetTemperature: NewInMemoryRoomMetric(),
		RoomHumidity:          NewInMemoryRoomMetric(),
		RoomRelay:             NewInMemoryRoomMetric(),
		Http:                  NewInMemoryHttpMetric(),
	}
}
