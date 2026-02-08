package queueconsumer

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/NaragamLakshmanaSai/traya/services/tests/models/db"
	"github.com/NaragamLakshmanaSai/traya/services/tests/repositories"
	"github.com/hibiken/asynq"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	TaskTests = "tests"
)

type TestPayload struct {
	TestID string `json:"test_id"`
}

type TestsQueueConsumer struct {
	TestRepository          *repositories.Test
	TestExecutionRepository *repositories.TestExecution
}

func (testsQueueConsumer *TestsQueueConsumer) Consumer() {

	redisOpt := asynq.RedisClientOpt{
		Addr: "localhost:6379",
	}

	// Asynq server config
	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 5,
			Queues: map[string]int{
				"tests_queue": 5,
				"default":     1,
			},
			ShutdownTimeout: 30 * time.Second,
		},
	)

	// Multiplexer
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskTests, testsQueueConsumer.ExecuteTest)

	// Graceful shutdown
	go func() {
		if err := srv.Run(mux); err != nil {
			log.Fatalf("asynq server stopped: %v", err)
		}
	}()

	waitForShutdown()
	log.Println("shutting down asynq worker...")
	srv.Shutdown()
}

// ---- Task handler
func (testsQueueConsumer *TestsQueueConsumer) ExecuteTest(ctx context.Context, t *asynq.Task) error {
	var payload TestPayload

	err := json.Unmarshal(t.Payload(), &payload)

	if err != nil {
		log.Printf("failed to unmarshal payload: %v", err)
		return err
	}

	objectID, err := bson.ObjectIDFromHex(payload.TestID)
	if err != nil {
		return err
	}

	// now safely query Mongo
	test, err := testsQueueConsumer.TestRepository.GetByID(ctx, objectID)

	testsQueueConsumer.RunLoadTest(test)

	return err
}

func (testsQueueConsumer *TestsQueueConsumer) RunLoadTest(test *db.Test) error {

	var (
		wg           sync.WaitGroup
		reqCh        = make(chan struct{}, test.Concurrency)
		mu           sync.Mutex
		successCount int
		errorCount   int
		startTime    = time.Now()
	)

	client := &http.Client{Timeout: 10 * time.Second}

	for i := 0; i < test.RequestCount; i++ {

		wg.Add(1)
		reqCh <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-reqCh }()

			var err error

			payloadBytes, err := json.Marshal(test.Payload)

			start := time.Now()
			req, _ := http.NewRequest(test.Method, test.Url, bytes.NewBuffer(payloadBytes))

			req.Header.Set("Content-Type", "application/json")

			for k, v := range test.Headers {
				req.Header.Set(k, v)
			}

			resp, err := client.Do(req)
			elapsed := time.Since(start)

			testExecution := db.TestExecution{
				TestID:         test.Id,
				ResponseTimeMs: elapsed.Milliseconds(),
				CreatedAt:      time.Now(),
				StatusCode:     resp.StatusCode,
			}

			bodyBytes, _ := io.ReadAll(resp.Body)
			var jsonResp any
			if json.Unmarshal(bodyBytes, &jsonResp) == nil {
				testExecution.Response = jsonResp
			} else {
				testExecution.Response = string(bodyBytes)
			}

			if err != nil {
				testExecution.Error = err.Error()
			}

			_, err = testsQueueConsumer.TestExecutionRepository.CreateNewTestExecution(context.Background(), testExecution)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errorCount++
				return
			}

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				successCount++
			} else {
				errorCount++
			}
			resp.Body.Close()
		}()
	}

	wg.Wait()

	totalTime := time.Since(startTime).Seconds()
	throughput := float64(test.RequestCount) / totalTime
	errorRate := float64(errorCount) * 100 / float64(test.RequestCount)

	_ = testsQueueConsumer.TestRepository.MarkCompleted(
		context.Background(),
		test.Id,
		throughput,
		errorRate,
	)

	return nil
}

// ---- OS signal handling
func waitForShutdown() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
