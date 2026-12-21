// iCON client scraper
package client

import (
	"context"
	"net/http"
	"net/url"

	"github.com/csutorasa/icon-metrics/pkg/model"
)

// Experimental!
// Client to write settings to an iCON device.
type IconWriterClient interface {
	// Experimental!
	// Sets the thermostat settings.
	SetThermostatSettings(ctx context.Context, tab int, thermosSettings model.ThermostatSettings, session *IconSession) error
	// Experimental!
	// Sets the general settings.
	SetGeneralSettings(ctx context.Context, tab int, generalSettings *model.GeneralSettings, session *IconSession) error
}

// Experimental!
// HTTP client to write settings to an iCON device.
type IconWriterHttpClient struct {
	client *http.Client
	url    *url.URL
}

// Experimental!
// Creates a new IconWriterClient.
func NewIconWriterClient(c *http.Client, baseUrl *url.URL) IconWriterClient {
	return &IconWriterHttpClient{
		client: c,
		url:    baseUrl,
	}
}

func (client *IconWriterHttpClient) SetThermostatSettings(ctx context.Context, tab int, thermosSettings model.ThermostatSettings, session *IconSession) error {
	formData := thermosSettings.ToValues(tab)
	return postAction(ctx, client.client, getUrlWithPath(client.url, "index.php"), formData, session)
}

func (client *IconWriterHttpClient) SetGeneralSettings(ctx context.Context, tab int, generalSettings *model.GeneralSettings, session *IconSession) error {
	formData := generalSettings.ToValues(tab)
	return postAction(ctx, client.client, getUrlWithPath(client.url, "index.php"), formData, session)
}
