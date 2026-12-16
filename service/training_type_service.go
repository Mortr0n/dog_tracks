package service

import (
	"context"
	"dog_tracks/object"
)

type TrainingTypeService struct {
	TrainingTypeRepository TrainingTypeRepositoryInterface
}

func NewTrainingTypeService(ttr TrainingTypeRepositoryInterface) TrainingTypeService {
	return TrainingTypeService{
		TrainingTypeRepository: ttr,
	}
}

func (ts TrainingTypeService) GetTrainingTypeByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Type, error) {
	return ts.TrainingTypeRepository.GetTrainingTypeByID(ctx, id, includeDeleted)
}

func (ts TrainingTypeService) GetAllTrainingTypes(ctx context.Context, includeDeleted bool) ([]object.Training_Type, error) {
	return ts.TrainingTypeRepository.GetAllTrainingTypes(ctx, includeDeleted)
}

func (ts TrainingTypeService) CreateTrainingType(ctx context.Context, tType object.Training_Type) (int, error) {
	tType.CreatedBy = tempUserID
	tType.UpdatedBy = tempUserID
	return ts.TrainingTypeRepository.CreateTrainingType(ctx, tType)
}

func (ts TrainingTypeService) UpdateTrainingType(ctx context.Context, tType object.Training_Type) (object.Training_Type, error) {
	tType.UpdatedBy = tempUserID
	return ts.TrainingTypeRepository.UpdateTrainingType(ctx, tType)
}

func (ts TrainingTypeService) DeleteTrainingType(ctx context.Context, id int) error {
	userID := tempUserID
	return ts.TrainingTypeRepository.DeleteTrainingType(ctx, id, userID)
}
