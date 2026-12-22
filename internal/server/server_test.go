package server_test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/csutorasa/icon-metrics/internal/server"
)

const testPort = 8888

var testClient = &http.Client{
	Transport: &http.Transport{
		Dial: (&net.Dialer{
			Timeout: 1 * time.Second,
		}).Dial,
	},
	Timeout: 1 * time.Second,
}

func newTestServer() server.IconMetricsServer {
	return server.NewIconMetricsServer(testPort)
}

func get(url string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost:%d/%s", testPort, url), nil)
	if err != nil {
		return nil, nil, err
	}
	res, err := testClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return res, nil, err
	}
	return res, body, nil
}

func getOk(url string) ([]byte, error) {
	res, body, err := get(url)
	if err != nil {
		return body, err
	}
	if res.StatusCode != 200 {
		return body, fmt.Errorf("expected status 200 got %d", res.StatusCode)
	}
	return body, nil
}
