package repository

import (
	"context"
	"dog_tracks/object"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TrainSessionPostgreSQLPGXRepository struct {
	db *pgxpool.Pool
}

func NewTrainingSessionPostgreSQLPGXRepository(db *pgxpool.Pool) *TrainSessionPostgreSQLPGXRepository {
	return &TrainSessionPostgreSQLPGXRepository{
		db: db,
	}
}

func (ts TrainSessionPostgreSQLPGXRepository) CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error) {

	return 0, fmt.Errorf("not implemented yet")
}

func (ts TrainSessionPostgreSQLPGXRepository) GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error) {

	var empty *object.Training_Session
	return empty, fmt.Errorf("not implemented yet")
}

func (ts TrainSessionPostgreSQLPGXRepository) GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error) {

	var empty []object.Training_Session
	return empty, fmt.Errorf("not implemented yet")
}

func (ts TrainSessionPostgreSQLPGXRepository) UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error) {

	var empty object.Training_Session
	return empty, fmt.Errorf("not implemented yet")
}

func (ts TrainSessionPostgreSQLPGXRepository) DeleteTrainingSession(ctx context.Context, id int, userId int) error {
	return fmt.Errorf("not implemented yet")
}
