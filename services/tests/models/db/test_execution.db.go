package db

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TestExecution struct {
	Id             bson.ObjectID `bson:"_id,omitempty"`
	TestID         bson.ObjectID `bson:"testId"`
	StatusCode     int           `bson:"statusCode,omitempty"`
	Error          string        `bson:"error,omitempty"`
	ResponseTimeMs int64         `bson:"responseTimeMs"`
	Response       any           `bson:"response,omitempty"`
	CreatedAt      time.Time     `bson:"createdAt"`
}

func (model *TestExecution) Creating() error {
	model.CreatedAt = time.Now()
	return nil
}
