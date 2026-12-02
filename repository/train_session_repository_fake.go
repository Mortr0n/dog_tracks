package repository

import (
	"context"
	"dog_tracks/helper"
	"dog_tracks/object"
	"fmt"
	"time"
)

var zeroSession = object.Training_Session{
	ID:              0,
	DogID:           0,
	TrainingTypeID:  0,
	StartedAt:       time.Time{},
	DurationSeconds: 0,
	Notes:           "",
	CreatedAt:       time.Time{},
	CreatedBy:       0,
	UpdatedAt:       time.Time{},
	UpdatedBy:       0,
	DeletedAt:       nil,
	DeletedBy:       nil,
}

type TrainSessionRepositoryFake struct {
	SessionMap                        map[int]object.Training_Session
	SessionMapCounter                 int
	GetTrainingSessionByIDFunc        func(id int, includeDeleted bool) (*object.Training_Session, error)
	GetAllTrainingSessionsByDogIDFunc func(id int, includeDeleted bool) ([]object.Training_Session, error)
	CreateTrainingSessionFunc         func(session object.Training_Session) (int, error)
	UpdateTrainingSessionFunc         func(session object.Training_Session) (object.Training_Session, error)
}

func NewTrainingSessionRepositoryFake() *TrainSessionRepositoryFake {
	return &TrainSessionRepositoryFake{
		SessionMap: map[int]object.Training_Session{
			1: recallTrain1,
			2: recallTrain2,
			3: leaveitTrain1,
			4: looseLeashTrain1,
			5: looseLeashTrain2,
			6: looseLeashTrain3,
		},
		SessionMapCounter: 6,
	}
}

func (ts *TrainSessionRepositoryFake) GetTrainingSessionByID(ctx context.Context, id int, includeDeleted bool) (*object.Training_Session, error) {
	if ts.GetTrainingSessionByIDFunc != nil {
		return ts.GetTrainingSessionByIDFunc(id, includeDeleted)
	}

	session, exists := ts.SessionMap[id]
	if !exists {
		return nil, fmt.Errorf("session at ID %v: %w", id, helper.ErrNotFound)
	}
	if !includeDeleted {
		if session.DeletedAt != nil {
			return nil, fmt.Errorf("non-deleted session ID %v: %w", id, helper.ErrNotFound)
		}
	}
	return &session, nil
}

func (ts *TrainSessionRepositoryFake) GetAllTrainingSessionsByDogID(ctx context.Context, id int, includeDeleted bool) ([]object.Training_Session, error) {
	if ts.GetAllTrainingSessionsByDogIDFunc != nil {
		return ts.GetAllTrainingSessionsByDogIDFunc(id, includeDeleted)
	}

	var sessions []object.Training_Session

	for _, session := range ts.SessionMap {
		if includeDeleted {
			if session.DogID == id {
				sessions = append(sessions, session)
			}
		}
		if !includeDeleted {
			if session.DogID == id && session.DeletedAt == nil {
				sessions = append(sessions, session)
			}
		}
	}

	if len(sessions) < 1 {
		return sessions, fmt.Errorf("sessions for Dog ID %v: %w", id, helper.ErrNotFound)
	}

	return sessions, nil
}

func (ts *TrainSessionRepositoryFake) CreateTrainingSession(ctx context.Context, session object.Training_Session) (int, error) {
	if ts.CreateTrainingSessionFunc != nil {
		return ts.CreateTrainingSessionFunc(session)
	}

	ts.SessionMapCounter = ts.SessionMapCounter + 1
	session.ID = ts.SessionMapCounter

	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()

	ts.SessionMap[session.ID] = session
	return session.ID, nil
}

func (ts *TrainSessionRepositoryFake) UpdateTrainingSession(ctx context.Context, session object.Training_Session) (object.Training_Session, error) {
	if ts.UpdateTrainingSessionFunc != nil {
		return ts.UpdateTrainingSessionFunc(session)
	}

	updateSession, exists := ts.SessionMap[session.ID]
	if !exists {
		return zeroSession, fmt.Errorf("session at ID %v: %w", session.ID, helper.ErrNotFound)
	}

	if updateSession.DeletedAt != nil || updateSession.DeletedBy != nil {
		return zeroSession, fmt.Errorf("session at ID %v: %w", session.ID, helper.ErrNotFound)
	}

	updateSession.DogID = session.DogID
	updateSession.DurationSeconds = session.DurationSeconds
	updateSession.Notes = session.Notes
	updateSession.StartedAt = session.StartedAt
	updateSession.TrainingTypeID = session.TrainingTypeID
	updateSession.UpdatedAt = time.Now()
	updateSession.UpdatedBy = session.UpdatedBy

	ts.SessionMap[session.ID] = updateSession
	return ts.SessionMap[session.ID], nil
}

func (ts *TrainSessionRepositoryFake) DeleteTrainingSession(ctx context.Context, id int, userID int) error {
	// once we have user service we can grab user IDs

	session, exists := ts.SessionMap[id]
	if !exists {
		return fmt.Errorf("session at ID %v: %w", id, helper.ErrNotFound)
	}
	now := time.Now()

	session.DeletedAt = &now
	session.DeletedBy = &userID

	ts.SessionMap[id] = session

	return nil
}
