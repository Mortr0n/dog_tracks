package service

import (
	"context"
	"dog_tracks/object"
)

var tempUserID = 1 //TODO: place holders until service can grab an accurate user.

type TrainingSessionService struct {
	TrainingSessionRepository TrainSessionRepositoryInterface
}

func NewTrainingSessionService(tr TrainSessionRepositoryInterface) TrainingSessionService {
	return TrainingSessionService{
		TrainingSessionRepository: tr,
	}
}

func (ts TrainingSessionService) GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error) {
	return ts.TrainingSessionRepository.GetTrainingSessionByID(ctx, id, includeDeleted)
}

func (ts TrainingSessionService) GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error) {
	return ts.TrainingSessionRepository.GetAllTrainingSessionsByDogID(ctx, id, includeDeleted)
}

func (ts TrainingSessionService) CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error) {
	//TODO: place holders until service can grab an accurate user.
	session.CreatedBy = tempUserID
	session.UpdatedBy = tempUserID
	return ts.TrainingSessionRepository.CreateTrainingSession(ctx, session)
}

func (ts TrainingSessionService) UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error) {
	session.UpdatedBy = tempUserID //TODO: place holders until service can grab an accurate user.
	return ts.TrainingSessionRepository.UpdateTrainingSession(ctx, session)
}

func (ts TrainingSessionService) DeleteTrainingSession(ctx context.Context, id int) error {
	return ts.TrainingSessionRepository.DeleteTrainingSession(ctx, id, tempUserID) //TODO: place holders until service can grab an accurate user.
}
