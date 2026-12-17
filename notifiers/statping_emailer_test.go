package notifiers

import (
	"github.com/razorpay/statping/database"
	"github.com/razorpay/statping/types/core"
	"github.com/razorpay/statping/types/failures"
	"github.com/razorpay/statping/types/notifications"
	"github.com/razorpay/statping/types/null"
	"github.com/razorpay/statping/types/services"
	"github.com/razorpay/statping/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var (
	testEmail string
)

func TestStatpingEmailerNotifier(t *testing.T) {
	err := utils.InitLogs()
	require.Nil(t, err)

	t.Parallel()
	db, err := database.OpenTester()
	require.Nil(t, err)
	db.AutoMigrate(&notifications.Notification{})
	notifications.SetDB(db)
	core.Example()

	testEmail = utils.Params.GetString("TEST_EMAIL")
	statpingMailer.Host = null.NewNullString(testEmail)
	statpingMailer.Enabled = null.NewNullBool(true)

	if testEmail == "" {
		t.Log("statping email notifier testing skipped, missing TEST_EMAIL environment variable")
		t.SkipNow()
	}

	t.Run("Load statping emailer", func(t *testing.T) {
		statpingMailer.Host = null.NewNullString(testEmail)
		statpingMailer.Delay = time.Duration(100 * time.Millisecond)
		statpingMailer.Limits = 3
		Add(statpingMailer)
		assert.Equal(t, "Hunter Long", statpingMailer.Author)
		assert.Equal(t, testEmail, statpingMailer.Host.String)
	})

	t.Run("statping emailer Within Limits", func(t *testing.T) {
		ok := statpingMailer.CanSend()
		assert.True(t, ok)
	})

	t.Run("statping emailer OnSave", func(t *testing.T) {
		_, err := statpingMailer.OnSave()
		assert.Nil(t, err)
	})

	t.Run("statping emailer OnFailure", func(t *testing.T) {
		_, err := statpingMailer.OnFailure(services.Example(false), failures.Example())
		assert.Nil(t, err)
	})

	t.Run("statping emailer OnSuccess", func(t *testing.T) {
		_, err := statpingMailer.OnSuccess(services.Example(true))
		assert.Nil(t, err)
	})

}

func TestStatpingEmailerPayloadOmitsSecrets(t *testing.T) {
	utils.InitEnvs()
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := ioutil.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()
	old := statpingEmailerHost
	statpingEmailerHost = srv.URL
	defer func() { statpingEmailerHost = old }()

	core.App = &core.Core{Name: "Status", Domain: "https://status.example.com", ApiSecret: "SECRET-API-VALUE"}
	mailer := &statpingEmailer{&notifications.Notification{Host: null.NewNullString("ops@example.com")}}
	svc := services.Service{
		Id: 1, Name: "api", Type: "http", Domain: "https://user:SVCPASS@internal.example.com",
		Headers:    null.NewNullString("Authorization=Bearer SVC-HEADER-TOKEN"),
		PostData:   null.NewNullString(`{"password":"SVC-POST-SECRET"}`),
		TLSCertKey: null.NewNullString("SVC-TLS-KEY"),
	}
	_, err := mailer.OnFailure(svc, failures.Failure{Issue: "Get https://internal.example.com/?token=ISSUE-TOKEN: timeout", Reason: "timeout"})
	require.Nil(t, err)
	assert.Contains(t, body, "ops@example.com")
	assert.Contains(t, body, `"name":"api"`)
	assert.Contains(t, body, `"reason":"timeout"`)
	for _, secret := range []string{"SECRET-API-VALUE", "api_secret", "SVCPASS", "SVC-HEADER-TOKEN", "SVC-POST-SECRET", "SVC-TLS-KEY", "ISSUE-TOKEN", "internal.example.com", `"issue"`} {
		assert.NotContains(t, body, secret)
	}
}
