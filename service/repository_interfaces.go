package service

import (
	"context"
	"dog_tracks/object"
)

type DogRepositoryInterface interface {
	GetDogByID(ctx context.Context, id int, includeDeleted bool) (*object.Dog, error)
	GetAllDogs(ctx context.Context, includeDeleted bool) ([]object.Dog, error)
	CreateDog(ctx context.Context, dog object.Dog, userId int) (int, error)
	UpdateDog(ctx context.Context, dog object.Dog, userId int) (object.Dog, error)
	DeleteDog(ctx context.Context, id int, userId int) error
}

type TrainSessionRepositoryInterface interface {
	GetTrainingSessionByID(id int, includeDeleted bool) (*object.Training_Session, error)
	GetAllTrainingSessionsByDogID(id int, includeDeleted bool) ([]object.Training_Session, error)
	CreateTrainingSession(session object.Training_Session) (int, error)
	UpdateTrainingSession(session object.Training_Session) (object.Training_Session, error)
	DeleteTrainingSession(id int, userID int) error
}
