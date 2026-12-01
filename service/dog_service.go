package service

import (
	"context"
	"dog_tracks/object"
)

type DogService struct {
	DogRepository DogRepositoryInterface
}

func NewDogService(dr DogRepositoryInterface) DogService {
	return DogService{
		DogRepository: dr,
	}
}

func (ds DogService) GetDogByID(ctx context.Context, id int, includeDeleted bool) (*object.Dog, error) {
	return ds.DogRepository.GetDogByID(ctx, id, includeDeleted)
}

func (ds DogService) GetAllDogs(ctx context.Context, includeDeleted bool) ([]object.Dog, error) {
	return ds.DogRepository.GetAllDogs(ctx, includeDeleted)
}

func (ds DogService) CreateDog(ctx context.Context, dog object.Dog, userID int) (int, error) {
	//TODO: place holders until service can grab an accurate user.
	dog.CreatedBy = tempUserID
	dog.UpdatedBy = tempUserID
	return ds.DogRepository.CreateDog(ctx, dog, userID)
}

func (ds DogService) UpdateDog(ctx context.Context, dog object.Dog, userID int) (object.Dog, error) {
	//TODO: place holders until service can grab an accurate user.
	dog.UpdatedBy = tempUserID
	return ds.DogRepository.UpdateDog(ctx, dog, userID)
}

func (ds DogService) DeleteDog(ctx context.Context, id int, userID int) error {
	return ds.DogRepository.DeleteDog(ctx, id, userID)
}
