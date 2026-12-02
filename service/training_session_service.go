package service

import (
	"context"
	"dog_tracks/object"
)

var tempUserID = 1 //TODO: place holders until service can grab an accurate user.

type TrainingService struct {
	TrainingSessionRepository TrainSessionRepositoryInterface
}

func NewTrainingSessionService(tr TrainSessionRepositoryInterface) TrainingService {
	return TrainingService{
		TrainingSessionRepository: tr,
	}
}

func (ts TrainingService) GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error) {
	return ts.TrainingSessionRepository.GetTrainingSessionByID(ctx, id, includeDeleted)
}

func (ts TrainingService) GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error) {
	return ts.TrainingSessionRepository.GetAllTrainingSessionsByDogID(ctx, id, includeDeleted)
}

func (ts TrainingService) CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error) {
	//TODO: place holders until service can grab an accurate user.
	session.CreatedBy = tempUserID
	session.UpdatedBy = tempUserID
	return ts.TrainingSessionRepository.CreateTrainingSession(ctx, session)
}

func (ts TrainingService) UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error) {
	session.UpdatedBy = tempUserID //TODO: place holders until service can grab an accurate user.
	return ts.TrainingSessionRepository.UpdateTrainingSession(ctx, session)
}

func (ts TrainingService) DeleteTrainingSession(ctx context.Context, id int) error {
	return ts.TrainingSessionRepository.DeleteTrainingSession(ctx, id, tempUserID) //TODO: place holders until service can grab an accurate user.
}
