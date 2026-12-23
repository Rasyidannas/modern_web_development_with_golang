package services

import (
	"net/http"
	"time"

	"modernWebDevelopment/models"
	"modernWebDevelopment/repositories"
)

type ResultsService struct {
	resultsRepository *repositories.ResultsRepository
	runnersRepository *repositories.RunnersRepository
}

func NewResultsService(
	resultsRepository *repositories.ResultsRepository,
	runnersRepository *repositories.RunnersRepository,
) *ResultsService {
	return &ResultsService{
		resultsRepository: resultsRepository,
		runnersRepository: runnersRepository,
	}
}

func (rs ResultsService) CreateResult(result *models.Result) (*models.Result, *models.ResponseError) {
	if result.RunnerID == "" {
		return nil, &models.ResponseError{
			Message: "Invalid runner ID",
			Status:  http.StatusBadRequest,
		}
	}

	if result.RaceResult == "" {
		return nil, &models.ResponseError{
			Message: "Invalid race result",
			Status:  http.StatusBadRequest,
		}
	}

	if result.Location == "" {
		return nil, &models.ResponseError{
			Message: "Invalid location",
			Status:  http.StatusBadRequest,
		}
	}

	if result.Position < 0 {
		return nil, &models.ResponseError{
			Message: "Invalid position",
			Status:  http.StatusBadRequest,
		}
	}

	currentYear := time.Now().Year()
	if result.Year < 0 || result.Year > currentYear {
		return nil, &models.ResponseError{
			Message: "Invalid year",
			Status:  http.StatusBadRequest,
		}
	}

	response, responseErr := rs.resultsRepository.CreateResult(result, currentYear)
	if responseErr != nil {
		return nil, responseErr
	}

	return response, nil
}

func (rs ResultsService) DeleteResult(resultId string) *models.ResponseError {
	if resultId == "" {
		return &models.ResponseError{
			Message: "Invalid result ID",
			Status:  http.StatusBadRequest,
		}
	}

	runner, responseErr := rs.runnersRepository.GetRunnerByResultId(resultId)
	if responseErr != nil {
		return responseErr
	}

	result := findResult(runner.Results, resultId)
	if result == nil {
		return &models.ResponseError{
			Message: "Result not found",
			Status:  http.StatusNotFound,
		}
	}

	// Remove the result from runner results
	filtered := make([]*models.Result, 0, len(runner.Results))
	for _, r := range runner.Results {
		if r.ID != resultId {
			filtered = append(filtered, r)
		}
	}
	runner.Results = filtered

	// Recalculate personal/season bests
	runner.PersonalBest = getPersonalBestResult(runner.Results)
	currentYear := time.Now().Year()
	if result.Year == currentYear {
		runner.SeasonBest = getSeasonBestResult(runner.Results, currentYear)
	} else {
		// keep season best as-is; recompute for current year to be safe
		runner.SeasonBest = getSeasonBestResult(runner.Results, currentYear)
	}

	return rs.runnersRepository.UpdateRunnerResults(runner)
}

func parseRaceResult(timeString string) (time.Duration, error) {
	return time.ParseDuration(
		timeString[0:2] + "h" +
			timeString[3:5] + "m" +
			timeString[6:8] + "s",
	)
}

func findResult(results []*models.Result, resultId string) *models.Result {
	for _, result := range results {
		if result.ID == resultId {
			return result
		}
	}
	return nil
}

func getPersonalBestResult(results []*models.Result) string {
	personalBest := ""
	var bestDuration time.Duration
	for _, result := range results {
		d, err := parseRaceResult(result.RaceResult)
		if err != nil {
			continue
		}
		if personalBest == "" || d < bestDuration {
			personalBest = result.RaceResult
			bestDuration = d
		}
	}
	return personalBest
}

func getSeasonBestResult(results []*models.Result, year int) string {
	seasonBest := ""
	var bestDuration time.Duration
	for _, result := range results {
		if result.Year != year {
			continue
		}
		d, err := parseRaceResult(result.RaceResult)
		if err != nil {
			continue
		}
		if seasonBest == "" || d < bestDuration {
			seasonBest = result.RaceResult
			bestDuration = d
		}
	}
	return seasonBest
}
