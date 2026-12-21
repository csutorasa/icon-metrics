package client

import (
	"context"
	"net/http"
	"net/url"

	"github.com/csutorasa/icon-metrics/pkg/model"
)

// Client to read data from an iCON device.
type IconReaderClient interface {
	// Reads data from the device.
	ReadValues(ctx context.Context, session *IconSession) (*model.DataPollResponse, error)
}

// HTTP client to read data from an iCON device.
type IconReaderHttpClient struct {
	client *http.Client
	url    *url.URL
}

// Creates a new IconReaderClient.
func NewIconReaderClient(c *http.Client, baseUrl *url.URL) IconReaderClient {
	return &IconReaderHttpClient{
		client: c,
		url:    baseUrl,
	}
}

func (client *IconReaderHttpClient) ReadValues(ctx context.Context, session *IconSession) (*model.DataPollResponse, error) {
	return postRead[model.DataPollResponse](ctx, client.client, getUrlWithPath(client.url, "index.php"), readValuesRequest(), session)
}

func readValuesRequest() url.Values {
	return url.Values{
		"tab": []string{"datapoll"},
	}
}
