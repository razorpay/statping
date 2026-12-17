package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/razorpay/statping/types/core"
	"github.com/razorpay/statping/types/users"
	"github.com/razorpay/statping/utils"
	"github.com/stretchr/testify/assert"
)

const csrfPayload = `{"username":"attacker","password":"password12345","admin":true}`

func csrfTestServer(t *testing.T, guarded bool) (http.Handler, *int, string) {
	utils.Params.Set("GO_ENV", "production")
	core.App.Setup = true
	core.App.ApiSecret = "csrf-test-secret"
	jwtKey = []byte("csrf-test-key")
	created := 0
	h := authenticated(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := DecodeJSON(r, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created++
	}, false)
	if guarded {
		h = csrfGuard(h)
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, JwtClaim{
		Username:       "admin",
		Admin:          true,
		StandardClaims: jwt.StandardClaims{ExpiresAt: time.Now().Add(time.Hour).Unix()},
	}).SignedString(jwtKey)
	assert.Nil(t, err)
	return h, &created, token
}

func csrfRequest(token, contentType string, headers map[string]string, query string) *http.Request {
	r := httptest.NewRequest("POST", "http://status.example.com/api/users"+query, strings.NewReader(csrfPayload))
	if token != "" {
		r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

func TestCSRFWithoutGuardIsExploitable(t *testing.T) {
	h, created, token := csrfTestServer(t, false)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, csrfRequest(token, "text/plain", map[string]string{"Origin": "https://evil.example"}, ""))
	assert.Equal(t, 200, rr.Code)
	assert.Equal(t, 1, *created)
}

func TestCSRFGuard(t *testing.T) {
	const own = "http://status.example.com"
	tests := []struct {
		name        string
		cookie      bool
		contentType string
		headers     map[string]string
		query       string
		method      string
		status      int
	}{
		{"cross-origin text/plain with cookie", true, "text/plain", map[string]string{"Origin": "https://evil.example"}, "", "POST", 403},
		{"cross-origin json with cookie", true, "application/json", map[string]string{"Origin": "https://evil.example"}, "", "POST", 403},
		{"cross-origin urlencoded with cookie", true, "application/x-www-form-urlencoded", map[string]string{"Origin": "https://evil.example"}, "", "POST", 403},
		{"null origin with cookie", true, "application/json", map[string]string{"Origin": "null"}, "", "POST", 403},
		{"no origin or referer with cookie", true, "application/json", nil, "", "POST", 403},
		{"same-origin text/plain with cookie", true, "text/plain", map[string]string{"Origin": own}, "", "POST", 415},
		{"same-origin json with cookie", true, "application/json", map[string]string{"Origin": own}, "", "POST", 200},
		{"same-origin json with charset", true, "application/json; charset=utf-8", map[string]string{"Origin": own}, "", "POST", 200},
		{"referer fallback", true, "application/json", map[string]string{"Referer": own + "/dashboard"}, "", "POST", 200},
		{"forwarded host", true, "application/json", map[string]string{"Origin": "https://status.public.example", "X-Forwarded-Host": "status.public.example"}, "", "POST", 200},
		{"cross-origin delete with cookie", true, "application/json", map[string]string{"Origin": "https://evil.example"}, "", "DELETE", 403},
		{"cross-origin get with cookie", true, "", map[string]string{"Origin": "https://evil.example"}, "", "GET", 200},
		{"bearer without origin", false, "application/json", map[string]string{"Authorization": "Bearer csrf-test-secret"}, "", "POST", 200},
		{"bearer with stray cookie and no origin", true, "application/json", map[string]string{"Authorization": "Bearer csrf-test-secret"}, "", "POST", 200},
		{"api query without origin", false, "application/json", nil, "?api=csrf-test-secret", "POST", 200},
		{"api query with stray cookie and no origin", true, "text/plain", nil, "?api=csrf-test-secret", "POST", 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, created, token := csrfTestServer(t, true)
			if !tc.cookie {
				token = ""
			}
			r := csrfRequest(token, tc.contentType, tc.headers, tc.query)
			r.Method = tc.method
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, r)
			if tc.status == 200 && tc.method == "GET" {
				assert.NotEqual(t, 403, rr.Code)
				return
			}
			assert.Equal(t, tc.status, rr.Code)
			if tc.status == 200 {
				assert.Equal(t, 1, *created)
			} else {
				assert.Equal(t, 0, *created)
			}
		})
	}
}

func TestCSRFGuardAllowsLoginWithoutCookie(t *testing.T) {
	called := false
	h := csrfGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	r := httptest.NewRequest("POST", "http://status.example.com/api/login", strings.NewReader("username=a&password=b"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(httptest.NewRecorder(), r)
	assert.True(t, called)
}

func TestJwtCookieAttributes(t *testing.T) {
	core.App.Domain = "https://status.example.com"
	defer func() { core.App.Domain = "" }()
	rr := httptest.NewRecorder()
	setJwtToken(&users.User{Username: "u"}, rr)
	c := rr.Result().Cookies()[0]
	assert.Equal(t, http.SameSiteLaxMode, c.SameSite)
	assert.True(t, c.Secure)
	assert.Equal(t, 24*60*60, c.MaxAge)
	claims, err := parseToken(c.Value)
	assert.Nil(t, err)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), time.Unix(claims.ExpiresAt, 0), time.Minute)
}

func TestJwtCookieSecureFlag(t *testing.T) {
	prevDomain := core.App.Domain
	defer func() {
		core.App.Domain = prevDomain
		utils.Params.Set("SECURE_COOKIE", false)
	}()
	for _, tc := range []struct {
		name   string
		domain string
		flag   bool
		secure bool
	}{
		{"https domain", "https://status.example.com", false, true},
		{"domain without scheme behind a TLS proxy", "status.example.com", true, true},
		{"plain http", "http://localhost:8080", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			core.App.Domain = tc.domain
			utils.Params.Set("SECURE_COOKIE", tc.flag)
			rr := httptest.NewRecorder()
			setJwtToken(&users.User{Username: "u"}, rr)
			assert.Equal(t, tc.secure, rr.Result().Cookies()[0].Secure)
		})
	}
}

func TestStateChangingRoutesRejectGet(t *testing.T) {
	router := Router()
	for _, path := range []string{"/api/renew", "/api/theme/create"} {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		assert.Equal(t, http.StatusMethodNotAllowed, rr.Code, path)
	}
}

func TestCSRFGuardAnonymousPublicRoutes(t *testing.T) {
	for _, tc := range []struct{ method, path, ct string }{
		{"GET", "/api/services", ""},
		{"GET", "/api/services/1/hits_data", ""},
		{"POST", "/api/login", "text/plain"},
		{"POST", "/api/login", "application/x-www-form-urlencoded"},
	} {
		called := false
		h := csrfGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
		r := httptest.NewRequest(tc.method, "http://status.example.com"+tc.path, strings.NewReader("x"))
		if tc.ct != "" {
			r.Header.Set("Content-Type", tc.ct)
		}
		r.Header.Set("Origin", "https://other.example")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, r)
		assert.True(t, called, tc.method+" "+tc.path)
		assert.Equal(t, 200, rr.Code)
	}
}
