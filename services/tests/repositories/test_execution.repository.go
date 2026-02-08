package repositories

import (
	"context"
	"strconv"

	"github.com/NaragamLakshmanaSai/traya/config"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models/db"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type TestExecution struct {
	Mongo  *mongo.Client
	Config *config.Config
}

func (repository *TestExecution) CreateNewTestExecution(ctx context.Context, TestExecution db.TestExecution) (*mongo.InsertOneResult, error) {
	err := TestExecution.Creating()
	if err != nil {
		return nil, err
	}

	collection := repository.Mongo.
		Database(repository.Config.MongodbDatabase).
		Collection(models.TestExecutions)

	doc, err := collection.InsertOne(ctx, TestExecution)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

func (repository *TestExecution) FindTestExecutionsByTestID(ctx *gin.Context, testID bson.ObjectID) ([]db.TestExecution, int64, error) {

	collection := repository.Mongo.
		Database(repository.Config.MongodbDatabase).
		Collection(models.TestExecutions)

	// pagination
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	skip := int64((page - 1) * limit)

	// filter
	filter := bson.M{"testId": testID}

	// total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOpts := options.
		Find().
		SetSkip(skip).
		SetLimit(int64(limit)).
		SetSort(bson.M{"createdAt": -1})

	cursor, err := collection.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var results []db.TestExecution
	if err := cursor.All(ctx, &results); err != nil {
		return nil, 0, err
	}

	return results, total, nil
}
