package repositories

import (
	"context"
	"net/http"
	"modernWebDevelopment/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RunnersRepository struct {
	client *mongo.Client
}

func NewRunnersRepository(client *mongo.Client) *RunnersRepository {
	return &RunnersRepository{
		client: client,
	}
}

func (rr RunnersRepository) CreateRunner(runner *models.Runner) (*models.Runner, *models.ResponseError) {
	collection := rr.client.Database("runners_db").Collection("runners")
	runner.IsActive = true
	runner.ObjectID = primitive.NewObjectID()

	_, err := collection.InsertOne(context.TODO(), runner)
	if err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	runner.ID = runner.ObjectID.Hex()
	return runner, nil
}

func (rr RunnersRepository) UpdateRunner(runner *models.Runner) *models.ResponseError {
	objectId, err := primitive.ObjectIDFromHex(runner.ID)
	if err != nil {
		return &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "_id", Value: objectId}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "first_name", Value: runner.FirstName},
		{Key: "last_name", Value: runner.LastName},
		{Key: "age", Value: runner.Age},
		{Key: "country", Value: runner.Country},
	}}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return nil
}

func (rr RunnersRepository) UpdateRunnerResults(runner *models.Runner) *models.ResponseError {
	objectId, err := primitive.ObjectIDFromHex(runner.ID)
	if err != nil {
		return &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "_id", Value: objectId}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "personal_best", Value: runner.PersonalBest},
		{Key: "season_best", Value: runner.SeasonBest},
		{Key: "results", Value: runner.Results},
	}}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return nil
}

func (rr RunnersRepository) DeleteRunner(runnerId string) *models.ResponseError {
	objectId, err := primitive.ObjectIDFromHex(runnerId)
	if err != nil {
		return &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "_id", Value: objectId}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "is_active", Value: false}}}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return nil
}

func (rr RunnersRepository) GetRunner(runnerId string) (*models.Runner, *models.ResponseError) {
	objectId, err := primitive.ObjectIDFromHex(runnerId)
	if err != nil {
		return nil, &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "_id", Value: objectId}}

	var runner models.Runner
	err = collection.FindOne(context.TODO(), filter).Decode(&runner)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, &models.ResponseError{
				Message: "Runner not found",
				Status:  http.StatusNotFound,
			}
		}
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	runner.ID = runner.ObjectID.Hex()
	for _, result := range runner.Results {
		result.ID = result.ObjectID.Hex()
	}

	return &runner, nil
}

func (rr RunnersRepository) GetRunnerByResultId(resultId string) (*models.Runner, *models.ResponseError) {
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

	runner.ID = runner.ObjectID.Hex()
	for _, result := range runner.Results {
		result.ID = result.ObjectID.Hex()
	}

	return &runner, nil
}

func (rr RunnersRepository) GetAllRunners() ([]*models.Runner, *models.ResponseError) {
	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{}
	findOptions := options.Find().SetProjection(bson.D{{Key: "results", Value: 0}})

	cursor, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}
	defer cursor.Close(context.TODO())

	var runners []*models.Runner
	for cursor.Next(context.TODO()) {
		var runner models.Runner
		err = cursor.Decode(&runner)
		if err != nil {
			return nil, &models.ResponseError{
				Message: err.Error(),
				Status:  http.StatusInternalServerError,
			}
		}

		runner.ID = runner.ObjectID.Hex()
		runners = append(runners, &runner)
	}

	if err := cursor.Err(); err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return runners, nil
}

func (rr RunnersRepository) GetRunnersByCountry(country string) ([]*models.Runner, *models.ResponseError) {
	collection := rr.client.Database("runners_db").Collection("runners")
	filter := bson.D{{Key: "country", Value: country}, {Key: "is_active", Value: true}}
	findOptions := options.Find().
		SetProjection(bson.D{{Key: "results", Value: 0}}).
		SetSort(bson.D{{Key: "personal_best", Value: 1}}).
		SetLimit(10)
	cursor, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}
	defer cursor.Close(context.TODO())

	var runners []*models.Runner
	for cursor.Next(context.TODO()) {
		var runner models.Runner
		err = cursor.Decode(&runner)
		if err != nil {
			return nil, &models.ResponseError{
				Message: err.Error(),
				Status:  http.StatusInternalServerError,
			}
		}
		runner.ID = runner.ObjectID.Hex()
		runners = append(runners, &runner)
	}

	if err := cursor.Err(); err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return runners, nil
}

func (rr RunnersRepository) GetRunnersByYear(year int) ([]*models.Runner, *models.ResponseError) {
	collection := rr.client.Database("runners_db").Collection("runners")
	pipeline := mongo.Pipeline{
		{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$results"}}}},
		{{Key: "$match", Value: bson.D{{Key: "results.year", Value: year}}}},
		{{Key: "$sort", Value: bson.D{{Key: "results.race_result", Value: 1}}}},
		{{Key: "$limit", Value: 10}},
	}

	cursor, err := collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}
	defer cursor.Close(context.TODO())

	var runners []*models.Runner
	for cursor.Next(context.TODO()) {
		var runner models.Runner
		if err := cursor.Decode(&runner); err != nil {
			return nil, &models.ResponseError{
				Message: err.Error(),
				Status:  http.StatusInternalServerError,
			}
		}
		runner.ID = runner.ObjectID.Hex()
		for _, result := range runner.Results {
			result.ID = result.ObjectID.Hex()
		}
		runners = append(runners, &runner)
	}

	if err := cursor.Err(); err != nil {
		return nil, &models.ResponseError{
			Message: err.Error(),
			Status:  http.StatusInternalServerError,
		}
	}

	return runners, nil
}
