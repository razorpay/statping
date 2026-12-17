package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/razorpay/statping/types/errors"
	"github.com/razorpay/statping/utils"
	Logger "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggableURL(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"no query", "/api/services", "/api/services"},
		{"harmless query is kept", "/api/services/1/hits?end=20&start=10", "/api/services/1/hits?end=20&start=10"},
		{"api secret", "/api/services?api=s3cret", "/api/services?api=REDACTED"},
		{"other params survive", "/api/services?api=s3cret&limit=5", "/api/services?api=REDACTED&limit=5"},
		{"repeated param", "/api/services?api=s3cret&api=s3cret2", "/api/services?api=REDACTED"},
		{"encoded name", "/api/services?%61pi=s3cret", "/api/services?api=REDACTED"},
		{"upper case name", "/api/services?API=s3cret", "/api/services?API=REDACTED"},
		{"oauth callback", "/oauth/google?code=s3cret&state=s3cret", "/oauth/google?code=REDACTED&state=REDACTED"},
		{"malformed pair is dropped", "/api/services?api=s3cret%zz", "/api/services"},
		{"userinfo and host are dropped", "http://user:s3cret@host/api/services", "/api/services"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.in)
			require.NoError(t, err)
			got := loggableURL(u)
			assert.Equal(t, tt.want, got)
			assert.NotContains(t, got, "s3cret")
		})
	}
}

// Debug level is included because it logs additional fields.
func TestRequestLogsOmitCredentials(t *testing.T) {
	oldOut, oldLevel := utils.Log.Out, utils.Log.GetLevel()
	defer func() {
		utils.Log.SetOutput(oldOut)
		utils.Log.SetLevel(oldLevel)
	}()

	querySecret, headerSecret, cookieSecret := utils.RandomString(32), utils.RandomString(32), utils.RandomString(32)
	handlers := map[string]http.HandlerFunc{
		"success": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) },
		"error":   func(w http.ResponseWriter, r *http.Request) { sendErrorJson(errors.New("failed"), w, r) },
	}
	for name, handler := range handlers {
		for _, level := range []Logger.Level{Logger.InfoLevel, Logger.DebugLevel} {
			t.Run(name+"/"+level.String(), func(t *testing.T) {
				var out bytes.Buffer
				utils.Log.SetOutput(&out)
				utils.Log.SetLevel(level)

				req := httptest.NewRequest("GET", "/api/services?api="+querySecret, nil)
				req.Header.Set("Authorization", "Bearer "+headerSecret)
				req.Header.Set("Cookie", cookieName+"="+cookieSecret)
				sendLog(handler).ServeHTTP(httptest.NewRecorder(), req)

				assert.Contains(t, out.String(), "/api/services?api=REDACTED")
				for _, secret := range []string{querySecret, headerSecret, cookieSecret} {
					assert.NotContains(t, out.String(), secret)
					assert.NotContains(t, utils.GetLastLine().FormatForHtml(), secret)
				}
			})
		}
	}
}
