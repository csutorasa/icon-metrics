package prometheus

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var roomParameters = append(genericParameters, "id", "room")

type PrometheusRoomMetric struct {
	gauge *prometheus.GaugeVec
}

func NewPrometheusRoomMetric(opts prometheus.GaugeOpts) *PrometheusRoomMetric {
	return &PrometheusRoomMetric{
		gauge: promauto.NewGaugeVec(opts, roomParameters),
	}
}

func (m *PrometheusRoomMetric) Set(sysId string, roomId string, roomName string, f float64) {
	m.gauge.WithLabelValues(sysId, roomId, roomName).Set(f)
}

func (m *PrometheusRoomMetric) RemoveSystem(sysId string) {
	m.gauge.DeletePartialMatch(prometheus.Labels{"sysId": sysId})
}

func (m *PrometheusRoomMetric) Remove(sysId string, roomId string, roomName string) {
	m.gauge.DeleteLabelValues(sysId, roomId, roomName)
}
