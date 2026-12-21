package client

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/csutorasa/icon-metrics/pkg/model"
)

func getUrlWithPath(baseUrl *url.URL, p string) string {
	u := new(url.URL)
	*u = *baseUrl
	u.Path = path.Join(u.Path, p)
	return u.String()
}

func postAction(ctx context.Context, client *http.Client, url string, formData url.Values, session *IconSession) error {
	_, err := postActionResponse(ctx, client, url, formData, session)
	return err
}

func postAuth(ctx context.Context, client *http.Client, url string, formData url.Values) (*http.Response, error) {
	return postActionResponse(ctx, client, url, formData, nil)
}

func postActionResponse(ctx context.Context, client *http.Client, url string, formData url.Values, session *IconSession) (*http.Response, error) {
	res, data, err := post[model.ActionResponse](ctx, client, url, formData, session, unmarshalJsonBody[model.ActionResponse])
	if err != nil {
		return nil, err
	}
	if !data.IsSuccess() {
		return res, data.CreateError()
	}
	return res, nil
}

func postRead[T any](ctx context.Context, client *http.Client, url string, formData url.Values, session *IconSession) (*T, error) {
	_, t, err := post[T](ctx, client, url, formData, session, unmarshalJsonBody[T])
	return t, err
}

func post[T any](ctx context.Context, client *http.Client, url string, formData url.Values, session *IconSession, parseBody func(body []byte) (*T, error)) (*http.Response, *T, error) {
	res, err := doNewPostRequest(ctx, client, url, formData, session)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return res, nil, err
	}
	if res.StatusCode != http.StatusOK {
		return res, nil, &ErrHttpStatus{StatusCode: res.StatusCode}
	}
	if session != nil {
		updateSessionFromResponse(res, session)
	}
	content, err := parseBody(body)
	return res, content, err
}

func doNewPostRequest(ctx context.Context, client *http.Client, url string, formData url.Values, session *IconSession) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if session != nil {
		err = addSessionToRequest(req, session)
		if err != nil {
			return nil, err
		}
	}
	return client.Do(req)
}
