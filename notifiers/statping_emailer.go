package notifiers

import (
	"bytes"
	"encoding/json"
	"github.com/razorpay/statping/types/core"
	"github.com/razorpay/statping/types/failures"
	"github.com/razorpay/statping/types/notifications"
	"github.com/razorpay/statping/types/notifier"
	"github.com/razorpay/statping/types/services"
	"github.com/razorpay/statping/utils"
	"time"
)

var _ notifier.Notifier = (*statpingEmailer)(nil)

const statpingEmailerName = "statping_emailer"

var statpingEmailerHost = "https://news.statping.com"

type statpingEmailer struct {
	*notifications.Notification
}

func (s *statpingEmailer) Select() *notifications.Notification {
	return s.Notification
}

func (s *statpingEmailer) Valid(values notifications.Values) error {
	return nil
}

var statpingMailer = &statpingEmailer{&notifications.Notification{
	Method:      statpingEmailerName,
	Title:       "Email",
	Description: "Send an email when a service becomes offline or back online using Statping's email service. You will need to verify your email address.",
	Author:      "Hunter Long",
	AuthorUrl:   "https://github.com/hunterlong",
	Delay:       time.Duration(10 * time.Second),
	Icon:        "fas envelope-square",
	Limits:      60,
	Form: []notifications.NotificationForm{{
		Type:        "email",
		Title:       "Send to Email Address",
		Placeholder: "info@statping.com",
		DbField:     "Host",
		Required:    true,
	}}},
}

// Send will send a HTTP Post to the slack webhooker API. It accepts type: string
func (s *statpingEmailer) sendStatpingEmail(msg statpingMail) (string, error) {
	data, _ := json.Marshal(msg)
	resp, _, err := utils.HttpRequest(statpingEmailerHost+"/notifier", "POST", "application/json", nil, bytes.NewBuffer(data), time.Duration(10*time.Second), true, nil)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func (s *statpingEmailer) OnTest() (string, error) {
	return "", nil
}

// statpingMail is an allow-list of the fields sent to the third-party host; never embed core.Core or services.Service
type statpingMail struct {
	Email   string         `json:"email"`
	Core    statpingCore   `json:"core"`
	Service statpingSvc    `json:"service"`
	Failure statpingFailed `json:"failure"`
}

type statpingCore struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
}

type statpingSvc struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Online bool   `json:"online"`
}

type statpingFailed struct {
	Issue     string    `json:"issue"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *statpingEmailer) newMail(srv services.Service, f failures.Failure) statpingMail {
	return statpingMail{
		Email:   s.Host.String,
		Core:    statpingCore{Name: core.App.Name, Domain: core.App.Domain},
		Service: statpingSvc{Id: srv.Id, Name: srv.Name, Type: srv.Type, Online: srv.Online},
		Failure: statpingFailed{Issue: f.Issue, Reason: f.Reason, CreatedAt: f.CreatedAt},
	}
}

// OnFailure will trigger failing service
func (s *statpingEmailer) OnFailure(srv services.Service, f failures.Failure) (string, error) {
	return s.sendStatpingEmail(s.newMail(srv, f))
}

// OnSuccess will trigger successful service
func (s *statpingEmailer) OnSuccess(srv services.Service) (string, error) {
	return s.sendStatpingEmail(s.newMail(srv, failures.Failure{}))
}

// OnSave will trigger when this notifier is saved
func (s *statpingEmailer) OnSave() (string, error) {
	out, err := s.sendStatpingEmail(s.newMail(services.Service{}, failures.Failure{}))
	log.Println("statping emailer response", out)
	return out, err
}
