package memory

import (
	"time"
)

type InMemoryHttpMetric struct {
}

func NewInMemoryHttpMetric() *InMemoryHttpMetric {
	return &InMemoryHttpMetric{}
}

func (m *InMemoryHttpMetric) Observe(sysId string, name string, statusCode int, duration time.Duration) {

}

func (m *InMemoryHttpMetric) RemoveSystem(sysId string) {

}
