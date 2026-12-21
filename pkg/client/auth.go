package client

import (
	"context"
	"net/http"
	"net/url"
)

// Auth session holder
type IconSession struct {
	sessionId string
}

// Returns true if the session has an ID.
func (s *IconSession) Valid() bool {
	return s != nil && s.sessionId != ""
}

// Manages auth to an iCON device.
type IconAuthClient interface {
	// Logs in with credentials and returns a session.
	Login(ctx context.Context, sysId string, password string) (*IconSession, error)
	// Logs out with a session.
	Logout(ctx context.Context, session *IconSession) error
}

// Creates a new AuthClient.
func NewAuthClient(c *http.Client, baseUrl *url.URL) IconAuthClient {
	return &IconPhpAuthClient{
		client: c,
		url:    baseUrl,
	}
}

// Manages PHP session to an iCON device.
type IconPhpAuthClient struct {
	client *http.Client
	url    *url.URL
}

func (client *IconPhpAuthClient) Login(ctx context.Context, sysId string, password string) (*IconSession, error) {
	res, err := postAuth(ctx, client.client, client.url.String(), loginRequest(sysId, password))
	if err != nil {
		return nil, err
	}
	return findSessonFromResponse(res)
}

func (client *IconPhpAuthClient) Logout(ctx context.Context, session *IconSession) error {
	return postAction(ctx, client.client, getUrlWithPath(client.url, "index.php"), logoutRequest(), session)
}

func loginRequest(sysId string, password string) url.Values {
	return url.Values{
		"sysid":    []string{sysId},
		"password": []string{password},
		"lang":     []string{"hu"},
		"tab":      []string{"login"},
		"form":     []string{"login"},
	}
}

func logoutRequest() url.Values {
	return url.Values{
		"logout": []string{"true"},
	}
}
