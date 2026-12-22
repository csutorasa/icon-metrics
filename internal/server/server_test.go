package server_test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/csutorasa/icon-metrics/internal/server"
)

func newTestServer() (server.IconMetricsServer, net.Listener, *testClient) {
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}
	addr := l.Addr().(*net.TCPAddr)
	s := server.NewIconMetricsServer(-1)
	c := &testClient{
		client: &http.Client{
			Transport: &http.Transport{
				Dial: (&net.Dialer{
					Timeout: 1 * time.Second,
				}).Dial,
			},
			Timeout: 1 * time.Second,
		},
		port: addr.Port,
	}
	return s, l, c
}

type testClient struct {
	client *http.Client
	port   int
}

func (c *testClient) get(url string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost:%d/%s", c.port, url), nil)
	if err != nil {
		return nil, nil, err
	}
	res, err := c.client.Do(req)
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

func (c *testClient) getOk(url string) ([]byte, error) {
	res, body, err := c.get(url)
	if err != nil {
		return body, err
	}
	if res.StatusCode != 200 {
		return body, fmt.Errorf("expected status 200 got %d", res.StatusCode)
	}
	return body, nil
}
