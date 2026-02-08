package db

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Test struct {
	Id           bson.ObjectID          `bson:"_id,omitempty"`
	Url          string                 `json:"url,omitempty" bson:"url"`
	Method       string                 `json:"method,omitempty" bson:"method"`
	Headers      map[string]string      `json:"headers" bson:"headers"`
	Payload      map[string]interface{} `json:"payload" bson:"payload"`
	RequestCount int                    `json:"requestCount,omitempty" bson:"requestCount"`
	Concurrency  int                    `json:"concurrency,omitempty" bson:"concurrency"`
	Throughput   float64                `json:"throughput,omitempty" bson:"throughput"`
	ErrorRate    float64                `json:"errorRate,omitempty" bson:"errorRate"`
	Status       string                 `json:"status,omitempty" bson:"status"`
	CreatedAt    time.Time              `json:"createdAt,omitempty" bson:"createdAt"`
	UpdatedAt    time.Time              `json:"updatedAt,omitempty" bson:"updatedAt"`
}

// Pre Hook function to set the createdAt and updatedAt fields when creating a new test
func (model *Test) Creating() error {
	model.CreatedAt = time.Now()
	model.UpdatedAt = time.Now()
	model.Status = "pending"
	return nil
}
