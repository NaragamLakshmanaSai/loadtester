package helpers

import "go.mongodb.org/mongo-driver/v2/bson"

func MergeRange(existing any, op string, val float64) bson.M {
	m := bson.M{}
	if existing != nil {
		m = existing.(bson.M)
	}
	m[op] = val
	return m
}
