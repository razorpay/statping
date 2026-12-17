package handlers

import (
	"net/url"
	"strings"
)

const redactedValue = "REDACTED"

// sensitiveParams are query parameters that can carry credentials, in lower case.
// `api` is the API secret or a user's API key, `code` and `state` come from OAuth callbacks.
var sensitiveParams = map[string]bool{
	"api":           true,
	"api_key":       true,
	"apikey":        true,
	"api_secret":    true,
	"access_token":  true,
	"refresh_token": true,
	"token":         true,
	"secret":        true,
	"client_secret": true,
	"password":      true,
	"code":          true,
	"state":         true,
}

// loggableURL returns the path and query of a request URL with credentials redacted.
// The query is rebuilt from its parsed form, so encoded parameter names are still matched
// and malformed pairs are dropped. Scheme, host and userinfo are never included.
func loggableURL(u *url.URL) string {
	path := u.EscapedPath()
	query := u.Query()
	if len(query) == 0 {
		return path
	}
	for name := range query {
		if sensitiveParams[strings.ToLower(name)] {
			query[name] = []string{redactedValue}
		}
	}
	return path + "?" + query.Encode()
}
