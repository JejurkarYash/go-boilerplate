package job

import (
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
)

const (
	TaskWelcome = "email:welcome"
)

type WelcomeEmailPyload struct {
	To        string `json:"to"`
	FirstName string `json:"firstName"`
}

func NewWelcomeEmailTask(to string, firstName string) (*asynq.Task, error) {
	payload, err := json.Marshal(WelcomeEmailPyload{
		To:        to,
		FirstName: firstName,
	})

	if err != nil {
		return nil, err
	}


	return asynq.NewTask(TaskWelcome, payload,
		asynq.MaxRetry(3),
		asynq.Queue("default"),
		asynq.Timeout(30*time.Second)), nil
}
