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
	GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error)
	GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error)
	CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error)
	UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error)
	DeleteTrainingSession(ctx context.Context, id int, userID int) error
}
