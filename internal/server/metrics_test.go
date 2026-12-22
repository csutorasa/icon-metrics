package server_test

import (
	"context"
	"testing"

	"github.com/csutorasa/icon-metrics/internal/server"
)

func TestMetricsResponse(t *testing.T) {
	testServer := newTestServer()
	err := testServer.Start()
	if err != nil {
		t.Fatalf("Failed to start the server %s", err.Error())
	}
	defer testServer.Stop(context.Background())
	res, _, err := get("/metrics")
	if err != nil {
		t.Fatalf("Failed to get the metrics %s", err.Error())
	}
	if res.StatusCode != 503 {
		t.Fatalf("expected status 503 got %d", res.StatusCode)
	}
	testServer.SetStatus(server.ServerStatusOK)
	_, err = getOk("/metrics")
	if err != nil {
		t.Fatalf("Failed to get the metrics %s", err.Error())
	}
}
