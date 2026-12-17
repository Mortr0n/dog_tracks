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

type TrainingTypePostgreSQLPGXRepository struct {
	db *pgxpool.Pool
}

func NewTrainingTypePGXRepository(db *pgxpool.Pool) *TrainingTypePostgreSQLPGXRepository {
	return &TrainingTypePostgreSQLPGXRepository{
		db: db,
	}
}

func (r TrainingTypePostgreSQLPGXRepository) CreateTrainingType(ctx context.Context, tType object.Training_Type) (int, error) {
	var id int
	if err := r.db.QueryRow(ctx,
		`
			INSERT INTO training_type
			(
				name,
				description,
				created_by,
				updated_by
			)
			VALUES (
				$1,
				$2,
				$3,
				$4
			)
			RETURNING id
		`,
		tType.Name,
		tType.Description,
		tType.CreatedBy,
		tType.UpdatedBy).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r TrainingTypePostgreSQLPGXRepository) GetTrainingTypeByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Type, error) {
	var tType object.Training_Type
	var row pgx.Row
	if includeDeleted {
		row = r.db.QueryRow(ctx, `SELECT * FROM training_type WHERE id = $1`, id)
	} else {
		row = r.db.QueryRow(ctx, `SELECT * FROM training_type WHERE id = $1 AND deleted_at IS NULL`, id)
	}

	if err := row.Scan(
		&tType.ID,
		&tType.Name,
		&tType.Description,
		&tType.CreatedAt,
		&tType.CreatedBy,
		&tType.UpdatedAt,
		&tType.UpdatedBy,
		&tType.DeletedAt,
		&tType.DeletedBy,
	); err != nil {
		if errors.Is(err, helper.ErrNotFound) {
			return nil, helper.ErrNotFound
		}
		return nil, err
	}
	return &tType, nil
}

func (r TrainingTypePostgreSQLPGXRepository) GetAllTrainingTypes(ctx context.Context, includeDeleted bool) ([]object.Training_Type, error) {
	var types []object.Training_Type
	var rows pgx.Rows
	var err error
	if includeDeleted {
		rows, err = r.db.Query(ctx,
			`
			SELECT * FROM training_type ORDER BY name
		`)
	} else {
		rows, err = r.db.Query(ctx,
			`
			SELECT * FROM training_type WHERE deleted_at IS NULL ORDER BY name
		`)
	}

	if err != nil {
		return types, err
	}
	defer rows.Close()

	for rows.Next() {
		var tType object.Training_Type
		if err := rows.Scan(
			&tType.ID,
			&tType.Name,
			&tType.Description,
			&tType.CreatedAt,
			&tType.CreatedBy,
			&tType.UpdatedAt,
			&tType.UpdatedBy,
			&tType.DeletedAt,
			&tType.DeletedBy,
		); err != nil {
			return types, err
		}
		types = append(types, tType)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if errors.Is(err, helper.ErrNotFound) {
		return types, helper.ErrNotFound
	}

	return types, nil
}

func (r TrainingTypePostgreSQLPGXRepository) UpdateTrainingType(ctx context.Context, tType object.Training_Type) (object.Training_Type, error) {
	var updatedType object.Training_Type
	if err := r.db.QueryRow(ctx,
		`
			UPDATE training_type 
			SET	name = $1,
				description = $2,
				updated_by = $3
			WHERE id = $4
			AND deleted_at IS NULL
			RETURNING id, name, description, created_at, created_by,
				updated_at, updated_by, deleted_at, deleted_by
		`,
		tType.Name,
		tType.Description,
		tType.UpdatedBy,
		tType.ID,
	).Scan(
		&updatedType.ID,
		&updatedType.Name,
		&updatedType.Description,
		&updatedType.CreatedAt,
		&updatedType.CreatedBy,
		&updatedType.UpdatedAt,
		&updatedType.UpdatedBy,
		&updatedType.DeletedAt,
		&updatedType.DeletedBy,
	); err != nil {
		if errors.Is(err, helper.ErrNotFound) {
			return updatedType, helper.ErrNotFound
		}
		return updatedType, err
	}

	return updatedType, nil
}

func (r TrainingTypePostgreSQLPGXRepository) DeleteTrainingType(ctx context.Context, id int, userID int) error {
	res, err := r.db.Exec(ctx,
		`
			UPDATE training_type set deleted_by = $1, deleted_at = $2
			WHERE id = $3 AND deleted_at IS NULL and deleted_by IS NULL
			RETURNING id
		`,
		userID,
		time.Now(),
		id,
	)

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
