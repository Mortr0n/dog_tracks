package service

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"dog_tracks/repository"
	"errors"
	"testing"
)

func TestGetDogByID(t *testing.T) {
	includeDeleted := false
	ctx := context.Background()

	dogRepository := repository.NewDogRepositoryFake()
	dogService := NewDogService(dogRepository)

	dog, err := dogService.GetDogByID(ctx, 1, includeDeleted)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if dog.ID != 1 {
		t.Errorf("Expected dog with ID 1, got %v", dog.ID)
	}
	if dog.Name != "Freyja" {
		t.Errorf("Expected dog with name 'Freyja', got %v", dog.Name)
	}
	if dog.Age != 5 {
		t.Errorf("Expected dog with age 5, got %v", dog.Age)
	}
}

func TestGetDogByIDNotFound(t *testing.T) {
	includeDeleted := false
	ctx := context.Background()

	dogRepository := repository.NewDogRepositoryFake()
	dogService := NewDogService(dogRepository)

	dog, err := dogService.GetDogByID(ctx, 999, includeDeleted)
	if err == nil {
		t.Errorf("Expected error for non-existent dog, got nil")
	}
	if dog != nil {
		t.Errorf("Expected nil dog for non-existent dog, got %v", dog)
	}
}

func TestGetAllDogs(t *testing.T) {
	includeDeleted := false
	ctx := context.Background()

	r := repository.NewDogRepositoryFake()
	s := NewDogService(r)

	dogs, err := s.GetAllDogs(ctx, includeDeleted)
	if err != nil {
		t.Errorf("error finding dogs, err: %v", err)
	}
	if len(dogs) != len(r.DogMap)-1 {
		t.Errorf("inaccurate number of dogs returned expected: %v, got %v", len(r.DogMap), len(dogs))
	}

	if !includeDeleted {
		for _, dog := range dogs {
			if dog.DeletedAt != nil || dog.DeletedBy != nil {
				t.Errorf("unexpected deleted dog found in list for ID: %v, deletedAt: %v, deletedBy: %v", dog.ID, dog.DeletedAt, *dog.DeletedBy)
			}
		}
	}

}
func TestCreateDog(t *testing.T) {
	// userID := 0
	ctx := context.Background()

	dogRepository := repository.NewDogRepositoryFake()
	dogService := NewDogService(dogRepository)

	newDog := object.Dog{
		ID:   0,
		Name: "Fenrir",
		Age:  1,
	}

	dogId, err := dogService.CreateDog(ctx, newDog)
	if err != nil {
		t.Fatalf("unable to create dog using %+v err:%v", newDog, err)
	}

	dog, err := dogRepository.GetDogByID(ctx, dogId, false)
	if err != nil {
		t.Fatalf("unable to get dog at ID: %v err: %v", dogId, err)
	}

	if dog.ID != dogId {
		t.Errorf("expected ID: %v, got %v", dogId, dog.ID)
	}

	if dog.Name != newDog.Name {
		t.Errorf("expected Name: %v, got %v", newDog.Name, dog.Name)
	}

	if dog.Age != newDog.Age {
		t.Errorf("expected Age: %v, got %v", newDog.Age, dog.Age)
	}
}

func TestUpdateDog(t *testing.T) {
	// userID := 0
	ctx := context.Background()

	dogRepository := repository.NewDogRepositoryFake()
	dogService := NewDogService(dogRepository)

	dogUpdate := object.Dog{
		ID:   1,
		Name: "Fenris",
		Age:  1,
	}

	dog, err := dogService.UpdateDog(ctx, dogUpdate)
	if err != nil {
		t.Fatalf("unable to update dog at ID: %v with err: %v", dogUpdate.ID, err)
	}

	if dog.Name != dogUpdate.Name || dog.Age != dogUpdate.Age {
		t.Errorf("dog expected %+v, got %+v", dogUpdate, dog)
	}
}

func TestUpdateDogNotFound(t *testing.T) {
	ctx := context.Background()
	dogRepository := repository.NewDogRepositoryFake()
	dogService := NewDogService(dogRepository)

	// userID := 0
	dogUpdate := object.Dog{
		ID:   -1,
		Name: "Fenris",
		Age:  1,
	}

	_, err := dogService.UpdateDog(ctx, dogUpdate)
	if err == nil {
		t.Fatalf("expected dog not found error")
	}

	if !errors.Is(err, helper.ErrNotFound) {
		t.Fatalf("should be not found error: %v", err.Error())
	}
}

func TestDeleteDog(t *testing.T) {
	includeDeleted := false
	ctx := context.Background()

	r := repository.NewDogRepositoryFake()
	s := NewDogService(r)

	dogId := 1
	userID := 0
	err := s.DeleteDog(ctx, dogId, userID)
	if err != nil {
		t.Fatalf("error deleting dog at ID: %v, err: %v", dogId, err)
	}

	dog, err := s.GetDogByID(ctx, 1, includeDeleted)
	if err == nil {
		t.Fatalf("dog %+v retrieved after deletion", dog)
	}
}
