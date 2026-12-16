package route

import (
	"dog_tracks/handler"
	"net/http"
)

type Route struct {
	DogHandler             handler.DogHandler
	TrainingSessionHandler handler.TrainingSessionHandler
	TrainingTypeHandler    handler.TrainingTypeHandler
}

func NewRoute(d handler.DogHandler, th handler.TrainingSessionHandler, tth handler.TrainingTypeHandler) Route {
	return Route{
		DogHandler:             d,
		TrainingSessionHandler: th,
		TrainingTypeHandler:    tth,
	}
}

func (dr Route) RegisterRoutes() {
	// DOG
	http.HandleFunc("/api/hello", dr.DogHandler.Hello)
	http.HandleFunc("GET /api/dog/{id}/{deleted}", dr.DogHandler.GetDogByID)
	http.HandleFunc("GET /api/dogs/{deleted}", dr.DogHandler.GetAllDogs)
	http.HandleFunc("POST /api/dog", dr.DogHandler.CreateDog)
	http.HandleFunc("PATCH /api/dog/{id}", dr.DogHandler.UpdateDog)
	http.HandleFunc("DELETE /api/dog/{id}", dr.DogHandler.DeleteDog)
	// TRAINING SESSION
	http.HandleFunc("GET /api/trainingsession/{id}/{deleted}", dr.TrainingSessionHandler.GetTrainingSessionByID)
	http.HandleFunc("GET /api/trainingsessions/{id}/{deleted}", dr.TrainingSessionHandler.GetAllTrainingSessionsByDogID)
	http.HandleFunc("POST /api/trainingsession", dr.TrainingSessionHandler.CreateTrainingSession)
	http.HandleFunc("PATCH /api/trainingsession/{id}", dr.TrainingSessionHandler.UpdateTrainingSession)
	http.HandleFunc("DELETE /api/trainingsession/{id}", dr.TrainingSessionHandler.DeleteTrainingSession)
	// TRAINING TYPE
	http.HandleFunc("GET /api/trainingtype/{id}/{deleted}", dr.TrainingTypeHandler.GetTrainingTypeByID)
	http.HandleFunc("GET /api/trainingtypes/{deleted}", dr.TrainingTypeHandler.GetAllTrainingTypes)
	http.HandleFunc("POST /api/trainingtype", dr.TrainingTypeHandler.CreateTrainingType)
	http.HandleFunc("PATCH /api/trainingtype/{id}", dr.TrainingTypeHandler.UpdateTrainingType)
	http.HandleFunc("DELETE /api/trainingtype/{id}", dr.TrainingTypeHandler.DeleteTrainingType)
}
