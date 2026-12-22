package server_test

import (
	"context"
	"testing"

	"github.com/csutorasa/icon-metrics/internal/server"
)

func TestStatusResponse(t *testing.T) {
	testServer, l, testClient := newTestServer()
	err := testServer.Start(l)
	if err != nil {
		t.Fatalf("Failed to start the server %s", err.Error())
	}
	defer testServer.Stop(context.Background())
	body, err := testClient.getOk("/status")
	if err != nil {
		t.Fatalf("Failed to get the status %s", err.Error())
	}
	if string(body) != string(server.ServerStatusStarting) {
		t.Fatalf("Expected starting status but got %s", string(body))
	}
	testServer.SetStatus(server.ServerStatusOK)
	body, err = testClient.getOk("/status")
	if err != nil {
		t.Fatalf("Failed to get the status %s", err.Error())
	}
	if string(body) != string(server.ServerStatusOK) {
		t.Fatalf("Expected starting status but got %s", string(body))
	}
	testServer.SetStatus(server.ServerStatusStopping)
	body, err = testClient.getOk("/status")
	if err != nil {
		t.Fatalf("Failed to get the status %s", err.Error())
	}
	if string(body) != string(server.ServerStatusStopping) {
		t.Fatalf("Expected starting status but got %s", string(body))
	}
}
