package domain

import (
	"github.com/NaragamLakshmanaSai/traya/config"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models/db"
	queueproducer "github.com/NaragamLakshmanaSai/traya/services/tests/queue_producers"
	"github.com/NaragamLakshmanaSai/traya/services/tests/repositories"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TestsDomain struct {
	TestRepository          *repositories.Test
	TestExeuctionRepository *repositories.TestExecution
	Config                  *config.Config
	RedisClient             *redis.Client
	TestsQueueProducer      *queueproducer.TestsQueueproducer
}

func (domain *TestsDomain) CreateTest(ctx *gin.Context, test db.Test) (string, error) {

	exec, err := domain.TestRepository.CreateNewTest(ctx, test)
	if err != nil {
		return "", err
	}

	objectID := exec.InsertedID.(bson.ObjectID)

	err = domain.TestsQueueProducer.EnqueueTest(objectID.Hex())
	if err != nil {
		return "", err
	}

	return objectID.Hex(), nil
}

func (domain *TestsDomain) FetchTests(ctx *gin.Context) ([]db.Test, int64, error) {

	tests, total, err := domain.TestRepository.FindTests(ctx)

	return tests, total, err
}

func (domain *TestsDomain) FetchTestExecutions(ctx *gin.Context, testID bson.ObjectID) ([]db.TestExecution, int64, error) {

	testExecutions, total, err := domain.TestExeuctionRepository.FindTestExecutionsByTestID(ctx, testID)

	return testExecutions, total, err
}
