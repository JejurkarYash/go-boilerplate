package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/JejurkarYash/go-boilerplate/internal/lib/email"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

var emailClient *email.EmailClient

// initializing the resend email client
func (j *JobService) InitHanders(cfg *config.Config, logger *zerolog.Logger) {
	emailClient = email.NewEmailClient(cfg, logger)
}

// send welcome email handlers
func (j *JobService) handleSendWelcomeEmailTask(ctx context.Context, t *asynq.Task) error {
	var p WelcomeEmailPyload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("failed to unmarshal welcome email payload: %w", err)
	}

	j.Logger.Info().
		Str("type", "welcome").
		Str("to", p.To).
		Msg("Processing welcome email task")

	err := emailClient.SendWelcomeEmail(
		p.To,
		p.FirstName,
	)
	if err != nil {
		j.Logger.Error().
			Str("type", "welcome").
			Str("to", p.To).
			Err(err).
			Msg("Failed to send welcome email")
		return err
	}

	j.Logger.Info().
		Str("type", "welcome").
		Str("to", p.To).
		Msg("Successfully sent welcome email")
	return nil

}
