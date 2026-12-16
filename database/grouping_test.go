package database

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubObject struct{}

func (stubObject) Db() Database { return nil }

func TestParseQueriesRejectsInjectedOrder(t *testing.T) {
	bad := []string{
		"CASE WHEN (1=1) THEN id ELSE -id END",
		"id,id desc",
		"id desc; DROP TABLE hits--",
		"(SELECT api_secret FROM core LIMIT 1)",
		"id desc desc",
		"id'",
		"1=1",
	}
	for _, order := range bad {
		r := httptest.NewRequest("GET", "/?order="+url.QueryEscape(order), nil)
		q, err := ParseQueries(r, stubObject{})
		assert.Nil(t, q, order)
		if assert.Error(t, err, order) {
			assert.Equal(t, "invalid order parameter", err.Error())
		}
	}
}

func TestValidOrderBy(t *testing.T) {
	for _, order := range []string{"id", "id desc", "created_at", "latency DESC", "ping_time asc"} {
		assert.True(t, validOrderBy.MatchString(order), order)
	}
}
