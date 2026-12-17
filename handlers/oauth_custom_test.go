package handlers

import (
	"fmt"
	"github.com/razorpay/statping/types/core"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newCustomProvider(t *testing.T, userStatus int, userBody string) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"tok","token_type":"Bearer","expires_in":3600}`)
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(userStatus)
		fmt.Fprint(w, userBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func setCustomOAuth(srv *httptest.Server, userEndpoint, users string) {
	core.App = &core.Core{}
	core.App.OAuth.CustomClientID = "id"
	core.App.OAuth.CustomClientSecret = "secret"
	core.App.OAuth.CustomEndpointToken = srv.URL + "/token"
	core.App.OAuth.CustomEndpointUser = userEndpoint
	core.App.OAuth.CustomUsers = users
}

func customCallback() *http.Request {
	return httptest.NewRequest("GET", "/oauth/custom?code=abc", nil)
}

func TestCustomOAuthRejectsUnvalidatedIdentity(t *testing.T) {
	prev := core.App
	defer func() { core.App = prev }()

	tests := []struct {
		Name       string
		Endpoint   string
		Users      string
		UserStatus int
		UserBody   string
	}{
		{"no user info endpoint", "", "a@example.com", 200, `{"email":"a@example.com","email_verified":true}`},
		{"no allow-list", "/user", "", 200, `{"email":"a@example.com","email_verified":true}`},
		{"user info non-2xx", "/user", "a@example.com", 401, `{"email":"a@example.com","email_verified":true}`},
		{"user info malformed", "/user", "a@example.com", 200, `not json`},
		{"user info empty identity", "/user", "a@example.com", 200, `{}`},
		{"identity not in allow-list", "/user", "b@example.com", 200, `{"email":"a@example.com","email_verified":true}`},
		{"username set to an allowed email", "/user", "a@example.com", 200, `{"email":"evil@example.com","email_verified":true,"preferred_username":"a@example.com"}`},
		{"login set to an allowed email", "/user", "a@example.com", 200, `{"login":"a@example.com"}`},
		{"unverified email", "/user", "a@example.com", 200, `{"email":"a@example.com","email_verified":false}`},
		{"email verification missing", "/user", "a@example.com", 200, `{"email":"a@example.com"}`},
	}
	for _, v := range tests {
		t.Run(v.Name, func(t *testing.T) {
			srv := newCustomProvider(t, v.UserStatus, v.UserBody)
			endpoint := ""
			if v.Endpoint != "" {
				endpoint = srv.URL + v.Endpoint
			}
			setCustomOAuth(srv, endpoint, v.Users)
			oauth, err := customOAuth(customCallback())
			assert.Error(t, err)
			assert.Nil(t, oauth)
		})
	}
}

func TestCustomOAuthAllowedIdentity(t *testing.T) {
	prev := core.App
	defer func() { core.App = prev }()

	tests := []struct {
		Name     string
		Users    string
		UserBody string
	}{
		{"email match", "x@example.com, A@Example.com", `{"email":"a@example.com","email_verified":true}`},
		{"username match", "alice", `{"preferred_username":"Alice"}`},
	}
	for _, v := range tests {
		t.Run(v.Name, func(t *testing.T) {
			srv := newCustomProvider(t, 200, v.UserBody)
			setCustomOAuth(srv, srv.URL+"/user", v.Users)
			oauth, err := customOAuth(customCallback())
			assert.NoError(t, err)
			if assert.NotNil(t, oauth) {
				assert.True(t, oauth.Email != "" || oauth.Username != "")
			}
		})
	}
}
