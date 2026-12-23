package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Runner struct {
	ID           string             `json:"id" bson:"-"`
	ObjectID     primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	FirstName    string             `json:"first_name" bson:"first_name"`
	LastName     string             `json:"last_name" bson:"last_name"`
	Age          int                `json:"age,omitempty" bson:"age,omitempty"`
	IsActive     bool               `json:"is_active" bson:"is_active"`
	Country      string             `json:"country" bson:"country"`
	PersonalBest string             `json:"personal_best,omitempty" bson:"personal_best,omitempty"`
	SeasonBest   string             `json:"season_best,omitempty" bson:"season_best,omitempty"`
	Results      []*Result          `json:"results,omitempty" bson:"results,omitempty"`
}
