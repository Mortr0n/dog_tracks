package service

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"dog_tracks/repository"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestGetNonDeletedTrainingTypeByID(t *testing.T) {
	includeDeleted := false
	ctx := context.Background()
	tTypeID := 2

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	expectedType := r.TrainingTypeMap[2]

	tType, err := s.GetTrainingTypeByID(ctx, tTypeID, includeDeleted)
	if err != nil {
		t.Fatalf("err: %v", err)
	}

	if !reflect.DeepEqual(*tType, expectedType) {
		helper.ObjectCheckFormatter(t, expectedType, *tType)
	}
}

func TestGetTrainingTypeByIDNotFound(t *testing.T) {
	includeDeleted := true
	tTypeID := 9999999
	ctx := context.Background()

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	tType, err := s.GetTrainingTypeByID(ctx, tTypeID, includeDeleted)
	if tType != nil {
		t.Fatalf("unexpected type found got %+v, expected nil", tType)
	}

	if !errors.Is(err, helper.ErrNotFound) {
		t.Fatalf("expected %v, got %v", helper.ErrNotFound, err)
	}
}

func TestGetTrainingTypeByIDDeletedTypeNotReturned(t *testing.T) {
	includeDeleted := false
	tTypeID := 5
	ctx := context.Background()

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	tType, err := s.GetTrainingTypeByID(ctx, tTypeID, includeDeleted)
	if tType != nil {
		t.Errorf("unexpected Training type found got %+v", tType)
	}

	if !errors.Is(err, helper.ErrNotFound) {
		t.Fatalf("incorrect error returned for not found ID expected: %v, got %v", helper.ErrNotFound, err)
	}
}

func TestCreateTrainingType(t *testing.T) {
	newTrainingType := object.Training_Type{
		ID:          1,
		Name:        "DeletedType",
		Description: "This is a deleted type",
	}

	ctx := context.Background()

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	before := time.Now()
	id, err := s.CreateTrainingType(ctx, newTrainingType)
	if err != nil {
		t.Errorf("training type creation fail err: %v", err)
	}
	after := time.Now()

	if id != r.TrainingTypeMapCounter {
		t.Errorf("unexpected ID returned from training type creation expected %v, got %v", r.TrainingTypeMapCounter, id)
	}

	createdType, err := s.GetTrainingTypeByID(ctx, id, false)
	if err != nil {
		t.Errorf("error retrieving created type err: %v", err)
	}

	if createdType == nil {
		t.Fatalf("no type returned at newly created types ID: %v", id)
	}

	if createdType.CreatedAt.Before(before) ||
		createdType.CreatedAt.After(after) ||
		createdType.UpdatedAt.Before(before) ||
		createdType.UpdatedAt.After(after) {
		t.Fatalf("inaccurate create time or update time for object expected between %v and %v got %+v", before, after, createdType)
	}

	newTrainingType.ID = r.TrainingTypeMapCounter
	newTrainingType.CreatedAt = createdType.CreatedAt
	newTrainingType.UpdatedAt = createdType.UpdatedAt
	newTrainingType.CreatedBy = userID
	newTrainingType.UpdatedBy = userID
	newTrainingType.DeletedAt = nil
	newTrainingType.DeletedBy = nil

	if !reflect.DeepEqual(*createdType, newTrainingType) {
		helper.ObjectCheckFormatter(t, newTrainingType, *createdType)
	}

}

func TestUpdateTrainingType(t *testing.T) {
	updateTrainingType := object.Training_Type{
		ID:          2,
		Name:        "Updated Type",
		Description: "This is an updated type",
	}

	ctx := context.Background()

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	before := time.Now()
	tType, err := s.UpdateTrainingType(ctx, updateTrainingType)
	if err != nil {
		t.Fatalf("error updating type err: %v", err)
	}
	after := time.Now()

	if tType.UpdatedAt.Before(before) || tType.UpdatedAt.After(after) {
		t.Errorf("update time outside of range.  Expected before %v and after %v got %v", before, after, tType.UpdatedAt)
	}

	updateTrainingType.CreatedAt = tType.CreatedAt
	updateTrainingType.UpdatedBy = userID
	updateTrainingType.CreatedBy = userID
	updateTrainingType.UpdatedAt = tType.UpdatedAt
	updateTrainingType.DeletedAt = nil
	updateTrainingType.DeletedBy = nil

	if !reflect.DeepEqual(updateTrainingType, tType) {
		helper.ObjectCheckFormatter(t, updateTrainingType, tType)
	}

}

func TestUpdateTrainingTypeNotFound(t *testing.T) {
	updateTrainingType := object.Training_Type{
		ID:          90999999,
		Name:        "Updated Type",
		Description: "This is an updated type",
	}

	ctx := context.Background()

	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	tType, err := s.UpdateTrainingType(ctx, updateTrainingType)
	if err == nil {
		t.Fatalf("no error returned on missing training type for update on id %v type found %+v", updateTrainingType.ID, tType)
	}
	if !errors.Is(err, helper.ErrNotFound) {
		t.Errorf("invalid error returned on id not found expected: %v, got %v", helper.ErrNotFound, err)
	}
}

func TestDeleteTrainingType(t *testing.T) {
	idToDelete := 2
	ctx := context.Background()
	r := repository.NewTrainingTypeRepositoryFake()
	s := NewTrainingTypeService(r)

	before := time.Now()
	if err := s.DeleteTrainingType(ctx, 2, userID); err != nil {
		t.Fatalf("error deleting type at id: %v, err: %v", idToDelete, err)
	}
	after := time.Now()

	deletedType, err := s.GetTrainingTypeByID(ctx, idToDelete, true)
	if err != nil {
		t.Fatalf("error retrieving deleted type at id: %v err: %v", idToDelete, err)
	}

	if *deletedType.DeletedBy != userID {
		t.Errorf("expected deleting userID: %v got: %v", userID, *deletedType.DeletedBy)
	}

	if deletedType.DeletedAt.Before(before) || deletedType.DeletedAt.After(after) {
		t.Errorf("expected deletedAt before %v and after %v got: %v", before, after, deletedType.DeletedAt)
	}
}
