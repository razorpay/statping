package handlers

import (
	"github.com/razorpay/statping/types/core"
	"github.com/stretchr/testify/assert"
	"testing"
)

type allowCase struct {
	name string
	list string
	want bool
	id   string
}

func allowCases(match string) []allowCase {
	return []allowCase{
		{"empty list rejects", "", false, match},
		{"whitespace-only list rejects", "  ", false, match},
		{"commas-only list rejects", " , ,", false, match},
		{"matching identity accepts", "other," + match, true, match},
		{"non-matching identity rejects", "someone-else", false, match},
		{"empty identity rejects empty list", "", false, ""},
		{"empty identity rejects blank entry", "a,,b", false, ""},
		{"case-insensitive match", " " + match + " ", true, swapCase(match)},
	}
}

func swapCase(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		} else if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func withOAuth(t *testing.T, f func(*core.Core)) {
	prev := core.App
	core.App = &core.Core{}
	defer func() { core.App = prev }()
	f(core.App)
}

func TestValidateGithubAllowList(t *testing.T) {
	for _, c := range allowCases("octocat") {
		t.Run("users "+c.name, func(t *testing.T) {
			withOAuth(t, func(app *core.Core) {
				app.GithubUsers = c.list
				assert.Equal(t, c.want, validateGithub(githubUser{Login: c.id}, nil))
			})
		})
		t.Run("orgs "+c.name, func(t *testing.T) {
			withOAuth(t, func(app *core.Core) {
				app.GithubOrgs = c.list
				assert.Equal(t, c.want, validateGithub(githubUser{Login: "x"}, []githubOrgs{{Login: c.id}}))
			})
		})
	}
}

func TestValidateGoogleAllowList(t *testing.T) {
	for _, c := range allowCases("a@example.com") {
		t.Run(c.name, func(t *testing.T) {
			withOAuth(t, func(app *core.Core) {
				app.GoogleUsers = c.list
				assert.Equal(t, c.want, validateGoogle(googleUserInfo{Email: c.id, VerifiedEmail: true}))
			})
		})
	}
	t.Run("hosted domain accepts", func(t *testing.T) {
		withOAuth(t, func(app *core.Core) {
			app.GoogleUsers = "example.com"
			assert.True(t, validateGoogle(googleUserInfo{Email: "z@other.com", Hd: "example.com", VerifiedEmail: true}))
		})
	})
	t.Run("unverified email rejects", func(t *testing.T) {
		withOAuth(t, func(app *core.Core) {
			app.GoogleUsers = "a@example.com"
			assert.False(t, validateGoogle(googleUserInfo{Email: "a@example.com"}))
		})
	})
}

func TestValidateSlackAllowList(t *testing.T) {
	for _, c := range allowCases("a@example.com") {
		t.Run("email "+c.name, func(t *testing.T) {
			withOAuth(t, func(app *core.Core) {
				app.SlackUsers = c.list
				id := slackIdentity{}
				id.User.Email = c.id
				assert.Equal(t, c.want, validateSlack(id))
			})
		})
		t.Run("name "+c.name, func(t *testing.T) {
			withOAuth(t, func(app *core.Core) {
				app.SlackUsers = c.list
				id := slackIdentity{}
				id.User.Name = c.id
				assert.Equal(t, c.want, validateSlack(id))
			})
		})
	}
}
