package prometheus

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var genericParameters = []string{"sysId"}

type PrometheusSystemMetric struct {
	gauge *prometheus.GaugeVec
}

func NewPrometheusSystemMetric(opts prometheus.GaugeOpts) *PrometheusSystemMetric {
	return &PrometheusSystemMetric{
		gauge: promauto.NewGaugeVec(opts, genericParameters),
	}
}

func (m *PrometheusSystemMetric) Set(sysId string, f float64) {
	m.gauge.WithLabelValues(sysId).Set(f)
}

func (m *PrometheusSystemMetric) Remove(sysId string) {
	m.gauge.DeleteLabelValues(sysId)
}
