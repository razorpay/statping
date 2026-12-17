package handlers

import (
	"encoding/json"
	"github.com/razorpay/statping/types/core"
	"github.com/razorpay/statping/types/errors"
	"github.com/razorpay/statping/utils"
	"golang.org/x/oauth2"
	"net/http"
	"strings"
	"time"
)

func customOAuth(r *http.Request) (*oAuth, error) {
	auth := core.App.OAuth
	code := r.URL.Query().Get("code")
	scopes := strings.Split(auth.CustomScopes, ",")
	config := &oauth2.Config{
		ClientID:     auth.CustomClientID,
		ClientSecret: auth.CustomClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  auth.CustomEndpointAuth,
			TokenURL: auth.CustomEndpointToken,
		},
		RedirectURL: core.App.Domain + basePath + "oauth/custom",
		Scopes:      scopes,
	}

	gg, err := config.Exchange(r.Context(), code)
	if err != nil {
		return nil, err
	}

	if !gg.Valid() {
		return nil, errors.New("oauth token is not valid")
	}

	info, err := returnCustomUserInfo(gg.AccessToken)
	if err != nil {
		return nil, err
	}

	if !validateCustom(info) {
		return nil, errors.New("custom oauth user is not allowed to login")
	}

	return &oAuth{
		Token:    gg,
		Username: strings.ToLower(info.username()),
		Email:    strings.ToLower(info.Email),
	}, nil
}

type customUserInfo struct {
	Email             string `json:"email"`
	EmailVerified     bool   `json:"email_verified"`
	PreferredUsername string `json:"preferred_username"`
	Login             string `json:"login"`
}

func (c customUserInfo) username() string {
	if c.PreferredUsername != "" {
		return c.PreferredUsername
	}
	return c.Login
}

func returnCustomUserInfo(token string) (customUserInfo, error) {
	endpoint := core.App.OAuth.CustomEndpointUser
	if endpoint == "" {
		return customUserInfo{}, errors.New("custom oauth user info endpoint is not configured")
	}
	headers := []string{"Authorization=Bearer " + token}
	resp, httpResp, err := utils.HttpRequest(endpoint, "GET", nil, headers, nil, 10*time.Second, true, nil)
	if err != nil {
		return customUserInfo{}, err
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode > 299 {
		return customUserInfo{}, errors.New("custom oauth user info request failed")
	}
	var info customUserInfo
	if err := json.Unmarshal(resp, &info); err != nil {
		return customUserInfo{}, err
	}
	if info.Email == "" && info.username() == "" {
		return customUserInfo{}, errors.New("custom oauth user info has no identity")
	}
	return info, nil
}

// validateCustom fails closed: an empty allow-list permits nobody.
// Entries with an @ match only a verified email, so a user-chosen username can never stand in for one.
func validateCustom(info customUserInfo) bool {
	for _, u := range strings.Split(core.App.OAuth.CustomUsers, ",") {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if strings.Contains(u, "@") {
			if info.EmailVerified && strings.EqualFold(info.Email, u) {
				return true
			}
			continue
		}
		if strings.EqualFold(info.username(), u) {
			return true
		}
	}
	return false
}
