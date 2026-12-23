package repositories

import (
	"context"
	"net/http"
	"modernWebDevelopment/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ResultsRepository struct {
	client *mongo.Client
}

func NewResultsRepository(client *mongo.Client) *ResultsRepository {
	return &ResultsRepository{
		client: client,
	}
}

func (rr ResultsRepository) CreateResult(result *models.Result, currentYear int) (*models.Result, *models.ResponseError) {
	objectId, err := primitive.ObjectIDFromHex(result.RunnerID)
	if err != nil {
		return nil, &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	result.ObjectID = primitive.NewObjectID()
	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "_id", Value: objectId}}

	push := bson.D{{Key: "results", Value: result}}
	setMin := bson.D{{Key: "personal_best", Value: result.RaceResult}}
	if result.Year == currentYear {
		setMin = append(setMin, bson.E{Key: "season_best", Value: result.RaceResult})
	}
	update := bson.D{
		{Key: "$push", Value: push},
		{Key: "$min", Value: setMin},
	}

	res, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}
	if res.MatchedCount == 0 {
		return nil, &models.ResponseError{
			Message: "Runner not found",
			Status:  http.StatusNotFound,
		}
	}

	return &models.Result{
		ID:         result.ObjectID.Hex(),
		RunnerID:   result.RunnerID,
		RaceResult: result.RaceResult,
		Location:   result.Location,
		Position:   result.Position,
		Year:       result.Year,
	}, nil
}

func (rr ResultsRepository) DeleteResult(resultId string) (*models.Result, *models.ResponseError) {
	objectId, err := primitive.ObjectIDFromHex(resultId)
	if err != nil {
		return nil, &models.ResponseError{
			Message: "Invalid result ID",
			Status:  http.StatusBadRequest,
		}
	}

	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "results", Value: bson.D{{Key: "$elemMatch", Value: bson.D{{Key: "_id", Value: objectId}}}}}}

	var runner models.Runner
	err = collection.FindOne(context.TODO(), filter).Decode(&runner)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, &models.ResponseError{
				Message: "Result not found",
				Status:  http.StatusNotFound,
			}
		}
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	for _, result := range runner.Results {
		if result.ObjectID == objectId {
			result.ID = result.ObjectID.Hex()
			return result, nil
		}
	}

	return nil, &models.ResponseError{
		Message: "Result not found",
		Status:  http.StatusNotFound,
	}
}
