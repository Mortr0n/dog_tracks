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

type DogPostgreSQLPGXRepository struct {
	db *pgxpool.Pool
}

func NewDogPostgreSQLPGXRepository(db *pgxpool.Pool) *DogPostgreSQLPGXRepository {
	return &DogPostgreSQLPGXRepository{
		db: db,
	}
}

func (r *DogPostgreSQLPGXRepository) CreateDog(ctx context.Context, dog object.Dog, userID int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, "INSERT INTO dog(name, age, created_by, updated_by) values($1, $2, $3, $4) RETURNING id", dog.Name, dog.Age, userID, userID).Scan(&id)
	if err != nil {
		fmt.Printf("unable to add dog +%v err: %v", dog, err)
		return 0, err
	}
	return id, nil
}

func (r *DogPostgreSQLPGXRepository) GetAllDogs(ctx context.Context, includeDeleted bool) ([]object.Dog, error) {
	var rows pgx.Rows
	var err error
	if includeDeleted {
		rows, err = r.db.Query(ctx, "SELECT * FROM dog order by id")
	} else {
		rows, err = r.db.Query(ctx, "SELECT * FROM dog where deleted_at IS NULL ORDER BY id")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dogs []object.Dog
	for rows.Next() {
		var dog object.Dog
		if err := rows.Scan(
			&dog.ID,
			&dog.Name,
			&dog.Age,
			&dog.CreatedAt,
			&dog.CreatedBy,
			&dog.UpdatedAt,
			&dog.UpdatedBy,
			&dog.DeletedAt,
			&dog.DeletedBy,
		); err != nil {
			return nil, err
		}
		dogs = append(dogs, dog)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return dogs, nil
}

func (r *DogPostgreSQLPGXRepository) GetDogByID(ctx context.Context, id int, includeDeleted bool) (*object.Dog, error) {
	var row pgx.Row
	if includeDeleted {
		row = r.db.QueryRow(ctx, "SELECT * from dog WHERE id = $1", id)
	} else {
		row = r.db.QueryRow(ctx, "SELECT * from dog WHERE id = $1 and deleted_at IS null", id)
	}

	var dog object.Dog
	if err := row.Scan(
		&dog.ID,
		&dog.Name,
		&dog.Age,
		&dog.CreatedAt,
		&dog.CreatedBy,
		&dog.UpdatedAt,
		&dog.UpdatedBy,
		&dog.DeletedAt,
		&dog.DeletedBy,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, helper.ErrNotFound
		}
		return nil, err
	}

	return &dog, nil
}

func (r *DogPostgreSQLPGXRepository) UpdateDog(ctx context.Context, dog object.Dog, userId int) (object.Dog, error) {
	var updatedDog object.Dog
	err := r.db.QueryRow(ctx,
		`
		UPDATE dog SET 
			name = $1, 
			age = $2, 
			updated_by = $3 
		WHERE id = $4
		AND deleted_at IS NULL
		RETURNING
			id,
			name,
			age,
			created_at,
			created_by,
			updated_at,
			updated_by,
			deleted_at,
			deleted_by
		`,
		dog.Name,
		dog.Age,
		userId,
		dog.ID).Scan(
		&updatedDog.ID,
		&updatedDog.Name,
		&updatedDog.Age,
		&updatedDog.CreatedAt,
		&updatedDog.CreatedBy,
		&updatedDog.UpdatedAt,
		&updatedDog.UpdatedBy,
		&updatedDog.DeletedAt,
		&updatedDog.DeletedBy,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return updatedDog, helper.ErrNotFound
		}
		return updatedDog, err
	}
	return updatedDog, nil
}

func (r *DogPostgreSQLPGXRepository) DeleteDog(ctx context.Context, id int, userId int) error {
	res, err := r.db.Exec(ctx, "UPDATE dog SET deleted_at = $1, deleted_by = $2 where id = $3 and deleted_at IS null", time.Now(), userId, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return helper.ErrNotFound
		}
		return err
	}

	rowsAffected := res.RowsAffected()
	if rowsAffected != 1 {
		return fmt.Errorf("More than one row marked deleted for ID: %v Rows affected: %v", id, rowsAffected)
	}
	return nil
}
