package repository

import (
	"context"
	"dog_tracks/object"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TrainingTypePostgreSQLPGXRepository struct {
	db *pgxpool.Pool
}

func NewTrainingTypePGXRepository(db *pgxpool.Pool) *TrainingTypePostgreSQLPGXRepository {
	return &TrainingTypePostgreSQLPGXRepository{
		db: db,
	}
}

func (r TrainingTypePostgreSQLPGXRepository) CreateTrainingType(ctx context.Context, tType object.Training_Type) (int, error) {
	return -1, fmt.Errorf("not implemented yet %v", "Nope")
}

func (r TrainingTypePostgreSQLPGXRepository) GetTrainingTypeByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Type, error) {
	return nil, fmt.Errorf("not implemented yet %v", "Nope")
}

func (r TrainingTypePostgreSQLPGXRepository) GetAllTrainingTypes(ctx context.Context, includeDeleted bool) ([]object.Training_Type, error) {
	var types []object.Training_Type
	return types, fmt.Errorf("not implemented yet %v", "Nope")
}

func (r TrainingTypePostgreSQLPGXRepository) UpdateTrainingType(ctx context.Context, tType object.Training_Type) (object.Training_Type, error) {
	return object.Training_Type{}, fmt.Errorf("not implemented yet %v", "Nope")
}

func (r TrainingTypePostgreSQLPGXRepository) DeleteTrainingType(ctx context.Context, id int, userID int) error {
	return fmt.Errorf("not implemented yet %v", "Nope")
}
