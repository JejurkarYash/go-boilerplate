package email

import (
	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/resend/resend-go/v3"
	"github.com/rs/zerolog"
)

type EmailClient struct {
	Client *resend.Client
	Logger *zerolog.Logger
}

// instantiate resend email client
func NewEmailClient(cfg *config.Config, logger *zerolog.Logger) *EmailClient {
	return &EmailClient{
		Client: resend.NewClient(cfg.Integration.ResentAPIKey),
		Logger: logger,
	}
}


// attaching sendemail method to email client ;
func (e *EmailClient) SendEmail(to, subject string, body string) error {

	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{to},
		Subject: subject,
		Html:    body,
	}

	sent, err := e.Client.Emails.Send(params)
	if err != nil {
		e.Logger.Error().Err(err).Str("to", to).Msg("failed to send email")
		return err
	}

	e.Logger.Info().Str("email_id", sent.Id).Str("to", to).Msg("email succesfully send")
	return nil
}
