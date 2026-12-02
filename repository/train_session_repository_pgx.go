package repository

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

func (r TrainSessionPostgreSQLPGXRepository) CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`
		INSERT INTO training_session
			(
				dog_id, 
				training_type_id, 
				started_at, 
				duration_seconds, 
				notes,
				created_by,
				updated_by
			) 
			VALUES (
				$1, $2, $3, $4, $5, $6, $7
				) 
			RETURNING id
		`,
		session.DogID,
		session.TrainingTypeID,
		session.StartedAt,
		session.DurationSeconds,
		session.Notes,
		session.CreatedBy,
		session.UpdatedBy).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r TrainSessionPostgreSQLPGXRepository) GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error) {
	var session object.Training_Session
	var row pgx.Row
	if includeDeleted {
		row = r.db.QueryRow(ctx, "SELECT * FROM training_session WHERE id = $1", id)
	} else {
		row = r.db.QueryRow(ctx, "SELECT * FROM training_session WHERE id = $1 and deleted_at IS NULL", id)
	}

	if err := row.Scan(
		&session.ID,
		&session.DogID,
		&session.TrainingTypeID,
		&session.StartedAt,
		&session.DurationSeconds,
		&session.Notes,
		&session.CreatedAt,
		&session.CreatedBy,
		&session.UpdatedAt,
		&session.UpdatedBy,
		&session.DeletedAt,
		&session.DeletedBy,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, helper.ErrNotFound
		}
		return nil, err
	}
	return &session, nil
}

func (r TrainSessionPostgreSQLPGXRepository) GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error) {
	var rows pgx.Rows
	var err error
	if includeDeleted {
		rows, err = r.db.Query(ctx, "SELECT * FROM training_session where dog_id = $1", id)
	} else {
		rows, err = r.db.Query(ctx, "SELECT * FROM training_session where dog_id = $1 and deleted_at IS NULL", id)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []object.Training_Session
	for rows.Next() {
		var session object.Training_Session
		if err := rows.Scan(
			&session.ID,
			&session.DogID,
			&session.TrainingTypeID,
			&session.StartedAt,
			&session.DurationSeconds,
			&session.Notes,
			&session.CreatedAt,
			&session.CreatedBy,
			&session.UpdatedAt,
			&session.UpdatedBy,
			&session.DeletedAt,
			&session.DeletedBy,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(sessions) == 0 {
		return nil, helper.ErrNotFound
	}

	return sessions, nil
}

func (r TrainSessionPostgreSQLPGXRepository) UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error) {
	var updatedSession object.Training_Session
	// testing scan in directly off of updated item instead of update then scan
	if err := r.db.QueryRow(ctx,
		`
		UPDATE training_session 
		SET dog_id = $1,
			training_type_id = $2,
			started_at = $3,
			duration_seconds = $4,
			notes = $5,
			updated_by = $6
		WHERE ID = $7 and deleted_at IS NULL 
		RETURNING id, dog_id, training_type_id, started_at, 
			duration_seconds, notes, created_at, created_by, 
			updated_at, updated_by, deleted_at, deleted_by
		`,
		session.DogID,
		session.TrainingTypeID,
		session.StartedAt,
		session.DurationSeconds,
		session.Notes,
		session.UpdatedBy,
		session.ID,
	).Scan(
		&updatedSession.ID,
		&updatedSession.DogID,
		&updatedSession.TrainingTypeID,
		&updatedSession.StartedAt,
		&updatedSession.DurationSeconds,
		&updatedSession.Notes,
		&updatedSession.CreatedAt,
		&updatedSession.CreatedBy,
		&updatedSession.UpdatedAt,
		&updatedSession.UpdatedBy,
		&updatedSession.DeletedAt,
		&updatedSession.DeletedBy,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return updatedSession, helper.ErrNotFound
		}
		return updatedSession, err
	}
	return updatedSession, nil
}

func (r TrainSessionPostgreSQLPGXRepository) DeleteTrainingSession(ctx context.Context, id int, userId int) error {
	res, err := r.db.Exec(ctx, "UPDATE training_session SET deleted_at = $1, deleted_by = $2 WHERE id = $3 and deleted_at is NUll", time.Now(), userId, id)
	if err != nil {
		return err
	}
	rowsAffected := res.RowsAffected()
	if rowsAffected != 1 {
		if rowsAffected == 0 {
			return helper.ErrNotFound
		}
		return fmt.Errorf("incorrect number of rows updated with %v affected by deletion update", rowsAffected)
	}
	return nil
}
