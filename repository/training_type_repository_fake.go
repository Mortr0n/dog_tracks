package repository

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"fmt"
	"time"
)

type TrainingTypeRepositoryFake struct {
	TrainingTypeMap         map[int]object.Training_Type
	TrainingTypeMapCounter  int
	GetTrainingTypeByIDFunc func(id int, includeDeleted bool) (*object.Training_Type, error)
	GetAllTrainingTypesFunc func(includeDeleted bool) ([]object.Training_Type, error)
}

func NewTrainingTypeRepositoryFake() *TrainingTypeRepositoryFake {
	return &TrainingTypeRepositoryFake{
		TrainingTypeMap: map[int]object.Training_Type{
			1: recall,
			2: looseLeash,
			3: leaveIt,
			4: stay,
			5: deletedType,
		},
		TrainingTypeMapCounter: 5,
	}
}

func (tt *TrainingTypeRepositoryFake) GetTrainingTypeByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Type, error) {
	if tt.GetTrainingTypeByIDFunc != nil {
		return tt.GetTrainingTypeByIDFunc(id, includeDeleted)
	}

	tType, exists := tt.TrainingTypeMap[id]
	if !exists {
		return nil, fmt.Errorf("training type at ID %v: %w", id, helper.ErrNotFound)
	}
	if !includeDeleted && tType.DeletedAt != nil {
		return nil, fmt.Errorf("non deleted type at ID %v: %w", id, helper.ErrNotFound)
	}

	return &tType, nil
}

func (tt *TrainingTypeRepositoryFake) GetAllTrainingTypes(ctx context.Context, includeDeleted bool) ([]object.Training_Type, error) {
	if tt.GetAllTrainingTypesFunc != nil {
		return tt.GetAllTrainingTypesFunc(includeDeleted)
	}

	var types []object.Training_Type
	for _, tType := range tt.TrainingTypeMap {
		if includeDeleted {
			types = append(types, tType)
		} else if tType.DeletedAt == nil && tType.DeletedBy == nil {
			types = append(types, tType)
		}
	}

	if len(types) < 1 {
		return types, fmt.Errorf("no types found %w", helper.ErrNotFound)
	}

	return types, nil
}

func (tt *TrainingTypeRepositoryFake) CreateTrainingType(ctx context.Context, tType object.Training_Type) (int, error) {
	counter := tt.TrainingTypeMapCounter + 1
	tType.ID = counter
	tType.CreatedAt = time.Now()
	tType.UpdatedAt = time.Now()

	tt.TrainingTypeMap[counter] = tType
	tt.TrainingTypeMapCounter = counter

	return tType.ID, nil
}

func (tt *TrainingTypeRepositoryFake) UpdateTrainingType(ctx context.Context, tType object.Training_Type) (object.Training_Type, error) {
	zeroType := object.Training_Type{}

	updateType, exists := tt.TrainingTypeMap[tType.ID]
	if !exists {
		return zeroType, fmt.Errorf("type at ID %v: %w", tType.ID, helper.ErrNotFound)
	}

	if updateType.DeletedAt != nil || updateType.DeletedBy != nil {
		return zeroType, fmt.Errorf("no non deleted type at ID %v: %w", tType.ID, helper.ErrNotFound)
	}

	updateType.UpdatedAt = time.Now()
	updateType.Description = tType.Description
	updateType.Name = tType.Name
	updateType.UpdatedBy = tType.UpdatedBy

	tt.TrainingTypeMap[tType.ID] = updateType

	return tt.TrainingTypeMap[tType.ID], nil
}

func (tt *TrainingTypeRepositoryFake) DeleteTrainingType(ctx context.Context, id int, userID int) error {
	deleteType, exists := tt.TrainingTypeMap[id]
	if !exists {
		return fmt.Errorf("type at ID %v: %w", deleteType.ID, helper.ErrNotFound)
	}

	if deleteType.DeletedAt != nil || deleteType.DeletedBy != nil {
		return fmt.Errorf("non deleted type at ID %v: %w", deleteType.ID, helper.ErrNotFound)
	}

	now := time.Now()
	deleteType.DeletedAt = &now
	deleteType.DeletedBy = &userID
	tt.TrainingTypeMap[id] = deleteType
	return nil
}
