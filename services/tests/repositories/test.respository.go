package repositories

import (
	"context"
	"errors"
	"strconv"

	"github.com/NaragamLakshmanaSai/traya/config"
	"github.com/NaragamLakshmanaSai/traya/services/tests/helpers"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models/db"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Test struct {
	Mongo  *mongo.Client
	Config *config.Config
}

func (repository *Test) CreateNewTest(ctx *gin.Context, test db.Test) (*mongo.InsertOneResult, error) {
	err := test.Creating()
	if err != nil {
		return nil, err
	}

	collection := repository.Mongo.
		Database(repository.Config.MongodbDatabase).
		Collection(models.Tests)

	doc, err := collection.InsertOne(ctx, test)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

func (repository *Test) GetByID(ctx context.Context, id bson.ObjectID) (*db.Test, error) {

	collection := repository.Mongo.
		Database(repository.Config.MongodbDatabase).
		Collection(models.Tests)

	var result db.Test

	err := collection.
		FindOne(ctx, bson.M{"_id": id}).
		Decode(&result)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}

func (r *Test) MarkCompleted(ctx context.Context, testID bson.ObjectID, throughput float64, errorRate float64) error {

	collection := r.Mongo.
		Database(r.Config.MongodbDatabase).
		Collection(models.Tests)

	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": testID},
		bson.M{
			"$set": bson.M{
				"status":     "completed",
				"throughput": throughput,
				"errorRate":  errorRate,
			},
		},
	)

	return err
}

func (repository *Test) FindTests(ctx *gin.Context) ([]db.Test, int64, error) {
	filter := bson.M{}

	if method := ctx.Query("method"); method != "" {
		filter["method"] = method
	}

	if url := ctx.Query("url"); url != "" {
		filter["url"] = url
	}

	if min := ctx.Query("minErrorRate"); min != "" {
		val, _ := strconv.ParseFloat(min, 64)
		filter["errorRate"] = bson.M{"$gte": val}
	}

	if max := ctx.Query("maxErrorRate"); max != "" {
		val, _ := strconv.ParseFloat(max, 64)
		filter["errorRate"] = helpers.MergeRange(filter["errorRate"], "$lte", val)
	}

	if min := ctx.Query("minThroughput"); min != "" {
		val, _ := strconv.ParseFloat(min, 64)
		filter["throughput"] = bson.M{"$gte": val}
	}

	if max := ctx.Query("maxThroughput"); max != "" {
		val, _ := strconv.ParseFloat(max, 64)
		filter["throughput"] = helpers.MergeRange(filter["throughput"], "$lte", val)
	}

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

	collection := repository.Mongo.
		Database(repository.Config.MongodbDatabase).
		Collection(models.Tests)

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

	var results []db.Test
	if err := cursor.All(ctx, &results); err != nil {
		return nil, 0, err
	}

	return results, total, nil
}
