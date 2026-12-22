package memory

import (
	"github.com/csutorasa/icon-metrics/internal/metrics"
)

type InMemoryRoomMetric struct {
	v map[string]map[metrics.RoomDescriptor]float64
}

func NewInMemoryRoomMetric() *InMemoryRoomMetric {
	return &InMemoryRoomMetric{
		v: map[string]map[metrics.RoomDescriptor]float64{},
	}
}

func (m *InMemoryRoomMetric) Get(sysId string, roomId string, roomName string) (float64, bool) {
	_, ok := m.v[sysId]
	if !ok {
		return 0, false
	}
	roomDescriptor := metrics.RoomDescriptor{
		Id:   roomId,
		Name: roomName,
	}
	f, ok := m.v[sysId][roomDescriptor]
	if !ok {
		return 0, false
	}
	return f, true
}

func (m *InMemoryRoomMetric) Set(sysId string, roomId string, roomName string, f float64) {
	_, ok := m.v[sysId]
	if !ok {
		m.v[sysId] = map[metrics.RoomDescriptor]float64{}
	}
	roomDescriptor := metrics.RoomDescriptor{
		Id:   roomId,
		Name: roomName,
	}
	m.v[sysId][roomDescriptor] = f
}

func (m *InMemoryRoomMetric) RemoveSystem(sysId string) {
	delete(m.v, sysId)
}

func (m *InMemoryRoomMetric) Remove(sysId string, roomId string, roomName string) {
	_, ok := m.v[sysId]
	if !ok {
		return
	}
	roomDescriptor := metrics.RoomDescriptor{
		Id:   roomId,
		Name: roomName,
	}
	delete(m.v[sysId], roomDescriptor)
}
