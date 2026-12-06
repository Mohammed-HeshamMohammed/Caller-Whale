package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// people is what this service asks the auth service about someone it is asked to start a personal chat with: their "who can message
// me" setting (D30) and whether the account is closed. Without AUTH_URL and AUTH_TOKEN it is nil, and personal chats keep to people
// who share an agency: message requests to anyone else stay off.
type people interface {
	reach(ctx context.Context, user string) (reach, error)
}

// reach is one person as personal chats need them. MessageMe is "requests" (anyone who finds them, with a request first), "agencies"
// (only people they share an agency with) or "nobody" (no new personal chats at all).
type reach struct {
	UserID    string `json:"user_id"`
	MessageMe string `json:"message_me"`
	Disabled  bool   `json:"disabled"`
	Found     bool   `json:"-"`
}

var errPeopleUnavailable = &apiError{http.StatusServiceUnavailable, "people_unavailable", "Personal chats cannot check this person right now. Try again in a moment."}

type peopleClient struct {
	base, token string
	http        *http.Client
}

func newPeople(base, token string) people {
	if base == "" || token == "" {
		return nil
	}
	return &peopleClient{base: base, token: token, http: &http.Client{Timeout: 5 * time.Second}}
}

// reach asks GET {AUTH_URL}/v1/internal/people/{user}/reach. Someone auth does not know is answered as not found.
func (p *peopleClient) reach(ctx context.Context, user string) (reach, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base+"/v1/internal/people/"+url.PathEscape(user)+"/reach", nil)
	if err != nil {
		return reach{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	res, err := p.http.Do(req)
	if err != nil {
		return reach{}, errPeopleUnavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		var r reach
		if err = json.NewDecoder(res.Body).Decode(&r); err != nil {
			return reach{}, fmt.Errorf("the auth service's answer about a person: %w", err)
		}
		r.Found = true
		return r, nil
	case http.StatusNotFound:
		return reach{UserID: user}, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return reach{}, errors.New("the auth service refused this service's AUTH_TOKEN")
	default:
		return reach{}, errPeopleUnavailable
	}
}
