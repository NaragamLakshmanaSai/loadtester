package queueproducer

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

type TestsQueueproducer struct {
	Client *asynq.Client
}

func (p *TestsQueueproducer) EnqueueTest(test_id string) error {
	payload, err := json.Marshal(map[string]string{
		"test_id": test_id,
	})
	if err != nil {
		return err
	}

	task := asynq.NewTask("tests", payload)

	_, err = p.Client.Enqueue(
		task,
		asynq.Queue("tests_queue"),
		asynq.MaxRetry(3),
	)

	return err
}
