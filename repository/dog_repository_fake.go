package repository

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"errors"
	"fmt"
	"time"
)

type DogRepositoryFake struct {
	DogMap         map[int]object.Dog
	DogMapCounter  int
	GetDogByIDFunc func(id int, includeDeleted bool) (*object.Dog, error)
	GetAllDogsFunc func(includeDeleted bool) ([]object.Dog, error)
	CreateDogFunc  func(dog object.Dog) (int, error)
	UpdateDogFunc  func(dog object.Dog) (object.Dog, error)
	DeleteDogFunc  func(id int) error
}

func NewDogRepositoryFake() *DogRepositoryFake {
	return &DogRepositoryFake{
		DogMap: map[int]object.Dog{
			1: Freyja,
			2: Fenrir,
			3: Badger,
			4: DeletedDog,
		},
		DogMapCounter: 4,
	}
}

func (dr DogRepositoryFake) GetDogByID(ctx context.Context, id int, includeDeleted bool) (*object.Dog, error) {

	if dr.GetDogByIDFunc != nil {
		return dr.GetDogByIDFunc(id, includeDeleted)
	}

	dog, exists := dr.DogMap[id]
	if !exists {
		return nil, fmt.Errorf("dog at ID: %v: %w", id, helper.ErrNotFound)
	}

	returnDog := dog.DeletedAt == nil

	if dog.DeletedAt != nil && includeDeleted {
		returnDog = true
	}

	if !returnDog {
		return nil, fmt.Errorf("non deleted dog at ID: %v, %w", id, helper.ErrNotFound)
	}

	return &dog, nil
}

func (dr DogRepositoryFake) GetAllDogs(ctx context.Context, includeDeleted bool) ([]object.Dog, error) {
	if dr.GetAllDogsFunc != nil {
		return dr.GetAllDogsFunc(includeDeleted)
	}

	var dogs []object.Dog
	for _, dog := range dr.DogMap {
		if includeDeleted {
			dogs = append(dogs, dog)
		} else {
			if dog.DeletedAt == nil && dog.DeletedBy == nil {
				dogs = append(dogs, dog)
			}
		}
	}

	if len(dogs) < 1 {
		return dogs, fmt.Errorf("no dogs returned: %w", helper.ErrNotFound)
	}

	return dogs, nil
}

func (dr DogRepositoryFake) CreateDog(ctx context.Context, dog object.Dog, userId int) (int, error) {

	if dr.CreateDogFunc != nil {
		return dr.CreateDogFunc(dog)
	}
	dr.DogMapCounter = dr.DogMapCounter + 1
	dogId := dr.DogMapCounter
	newDog := object.Dog{
		ID:        dogId,
		Name:      dog.Name,
		Age:       dog.Age,
		CreatedAt: time.Now(),
		CreatedBy: userId,
		UpdatedAt: time.Now(),
		UpdatedBy: userId,
	}
	dr.DogMap[newDog.ID] = newDog
	// need to return the actual dog id
	return newDog.ID, nil
}

func (dr DogRepositoryFake) UpdateDog(ctx context.Context, dog object.Dog, userId int) (object.Dog, error) {
	if dr.UpdateDogFunc != nil {
		return dr.UpdateDogFunc(dog)
	}

	emptyDog := object.Dog{ID: 0, Name: "", Age: 0}

	id := dog.ID
	mappedDog, exists := dr.DogMap[id]
	if !exists {
		return emptyDog, fmt.Errorf("dog at ID: %v: %w", id, helper.ErrNotFound)
	}

	if mappedDog.DeletedAt != nil || mappedDog.DeletedBy != nil {
		return emptyDog, fmt.Errorf("dog at ID: %v: %w", id, helper.ErrNotFound)
	}

	mappedDog.Age = dog.Age
	mappedDog.Name = dog.Name
	mappedDog.UpdatedAt = time.Now()
	mappedDog.UpdatedBy = userId

	dr.DogMap[id] = mappedDog

	return dr.DogMap[id], nil
}

func (dr DogRepositoryFake) DeleteDog(ctx context.Context, id int, userId int) error {
	if dr.DeleteDogFunc != nil {
		return dr.DeleteDogFunc(id)
	}

	dog, exists := dr.DogMap[id]
	if !exists {
		errMsg := fmt.Sprintf("dog at ID: %v not found", id)
		return errors.New(errMsg)
	}

	dog = dr.DogMap[id]
	now := time.Now()
	dog.DeletedAt = &now
	dog.DeletedBy = &userId
	dr.DogMap[id] = dog

	return nil
}
