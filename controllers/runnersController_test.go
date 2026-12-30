package controllers

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"modernWebDevelopment/repositories"
	"modernWebDevelopment/services"
	"testing"
	"net/http/httptest"
	"net/http"
	"github.com/DATA-DOG/go-sqlmock"	
	"github.com/stretchr/testify/assert"
	"modernWebDevelopment/models"
	"encoding/json"
)

func initTestRouter(dbHandler *sql.DB) *gin.Engine {
	runnersRepository := repositories.NewRunnersRepository(dbHandler)
	runnsersService := services.NewRunnersService(runnersRepository, nil)
	runnersController := NewRunnersController(runnsersService)

	router := gin.Default()
	router.GET("/runner", runnersController.GetRunnersBatch)

	return router
}

func TestGetRunnersResponse(t *testing.T) {
	dbHandler, mock, _ := sqlmock.New()
	defer dbHandler.Close()

	columns := []string{"id", "first_name", "last_name", "age", "is_active", "country", "personal_best", "season_best"}
	mock.ExpectQuery("SELECT *").WillReturnRows(
		sqlmock.NewRows(columns).
		AddRow("1", "John", "Smith", 30, true, "United States", "02:00:41", "02:13:13").
		AddRow("2", "Marijana", "Komatinovic", 30, true, "Serbia", "01:18:28", "01:18:28"))

	router := initTestRouter(dbHandler)
	request, _ := http.NewRequest("GET", "/runner", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Result().StatusCode)
	var runners []*models.Runner
	json.Unmarshal(recorder.Body.Bytes(), &runners)
	assert.NotEmpty(t, runners)
	assert.Equal(t, 2, len(runners))
}
