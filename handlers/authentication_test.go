package handlers

import (
	"net/http"
	"testing"

	"github.com/razorpay/statping/types/core"
	"github.com/stretchr/testify/assert"
)

func TestHasAuthorizationHeaderEmptySecret(t *testing.T) {
	old := core.App
	defer func() { core.App = old }()

	req := func(h string) *http.Request {
		r, _ := http.NewRequest("GET", "/", nil)
		if h != "" {
			r.Header["Authorization"] = []string{h}
		}
		return r
	}

	core.App = &core.Core{ApiSecret: ""}
	assert.False(t, hasAuthorizationHeader(req("Bearer ")))
	assert.False(t, hasAuthorizationHeader(req("")))
	assert.False(t, hasAuthorizationHeader(req("Bearer anything")))

	core.App = &core.Core{ApiSecret: "s3cret"}
	assert.False(t, hasAuthorizationHeader(req("Bearer ")))
	assert.False(t, hasAuthorizationHeader(req("Bearer wrong")))
	assert.True(t, hasAuthorizationHeader(req("Bearer s3cret")))
	assert.True(t, hasAuthorizationHeader(req("s3cret")))
}
