package client

import (
	"net/http"
)

// session cookie name
const phpSessionId = "PHPSESSID"

func findSessonFromResponse(res *http.Response) (*IconSession, error) {
	var session *IconSession
	for _, cookie := range res.Cookies() {
		if cookie.Name == phpSessionId {
			if session != nil {
				return nil, ErrMultipleSessionFound
			}
			session = &IconSession{
				sessionId: cookie.Value,
			}
		}
	}
	if session == nil {
		return nil, ErrNoSessionFound
	}
	return session, nil
}

func updateSessionFromResponse(res *http.Response, session *IconSession) {
	if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		session.sessionId = ""
		return
	}
	s, err := findSessonFromResponse(res)
	if err == nil {
		*session = *s
	}
}

func addSessionToRequest(req *http.Request, session *IconSession) error {
	if !session.Valid() {
		return ErrInvalidSession
	}
	sessionIds := req.CookiesNamed(phpSessionId)
	if len(sessionIds) == 0 {
		req.AddCookie(&http.Cookie{Name: phpSessionId, Value: session.sessionId})
		return nil
	}
	if len(sessionIds) == 1 {
		sessionIds[0].Value = session.sessionId
		return nil
	}
	return ErrMultipleSessionFound
}
