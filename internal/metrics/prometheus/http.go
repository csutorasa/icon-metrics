package prometheus

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var httpParameters = append(genericParameters, "name", "response")

type PrometheusHttpMetric struct {
	summary *prometheus.SummaryVec
}

func NewPrometheusHttpMetric(opts prometheus.SummaryOpts) *PrometheusHttpMetric {
	return &PrometheusHttpMetric{
		summary: promauto.NewSummaryVec(opts, httpParameters),
	}
}

func (m *PrometheusHttpMetric) Observe(sysId string, name string, statusCode int, duration time.Duration) {
	m.summary.WithLabelValues(sysId, name, strconv.Itoa(statusCode)).Observe(duration.Seconds())
}

func (m *PrometheusHttpMetric) RemoveSystem(sysId string) {
	m.summary.DeletePartialMatch(prometheus.Labels{"sysId": sysId})
}
