package memory

type InMemorySystemMetric struct {
	v map[string]float64
}

func NewInMemorySystemMetric() *InMemorySystemMetric {
	return &InMemorySystemMetric{
		v: map[string]float64{},
	}
}

func (m *InMemorySystemMetric) Get(sysId string) (float64, bool) {
	f, ok := m.v[sysId]
	if !ok {
		return 0, false
	}
	return f, true
}

func (m *InMemorySystemMetric) Set(sysId string, f float64) {
	m.v[sysId] = f
}

func (m *InMemorySystemMetric) Remove(sysId string) {
	delete(m.v, sysId)
}
