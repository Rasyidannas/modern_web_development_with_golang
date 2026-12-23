package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Result struct {
	ID         string             `json:"id" bson:"-"`
	ObjectID   primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	RunnerID   string             `json:"runner_id" bson:"runner_id"`
	RaceResult string             `json:"race_result" bson:"race_result"`
	Location   string             `json:"location" bson:"location"`
	Position   int                `json:"position,omitempty" bson:"position,omitempty"`
	Year       int                `json:"year" bson:"year"`
}
