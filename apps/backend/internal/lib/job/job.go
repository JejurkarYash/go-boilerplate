package job

import (
	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

type JobService struct {
	Client *asynq.Client
	Server *asynq.Server
	Logger *zerolog.Logger
}

// func for initializing the jobservice
func NewJobService(logger *zerolog.Logger, cfg *config.Config) *JobService {
	redisAddres := cfg.Redis.Address

	// job worker
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr: redisAddres,
	})

	// job processing worker
	server := asynq.NewServer(asynq.RedisClientOpt{
		Addr: redisAddres,
	}, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"critical": 10, // Higher Priority Queue for important emails
			"default":  6,  // Medium Priority Queue for emails
			"low":      1,  // Low Priority Queue for emails
		},
	})

	return &JobService{
		Client: client,
		Server: server,
		Logger: logger,
	}

}

// method to start JobService
func (j *JobService) Start() error {
	// Register Task handlers
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskWelcome, j.handleSendWelcomeEmailTask)

	j.Logger.Info().Msg("Starting the background job server")
	if err := j.Server.Start(mux); err != nil {
		return err
	}

	return nil
}

// method to handle graceful shutdown of job service
func (j *JobService) Stop() {
	j.Logger.Info().Msg("Stopping Background job server")
	j.Server.Shutdown()
	j.Client.Close()
}
