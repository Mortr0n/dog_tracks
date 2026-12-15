package handler

import (
	"dog_tracks/helper"
	"dog_tracks/object"
	"dog_tracks/service"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type TrainingSessionHandler struct {
	TrainingService service.TrainingSessionService
}

func NewTrainingSessionHandler(s service.TrainingSessionService) TrainingSessionHandler {
	return TrainingSessionHandler{
		TrainingService: s,
	}
}

func (th TrainingSessionHandler) GetTrainingSessionByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	deleted := r.PathValue("deleted")

	includeDeleted, _ := strconv.ParseBool(deleted)

	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert id: %v to int err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	session, err := th.TrainingService.GetTrainingSessionByID(ctx, id, includeDeleted)
	if err != nil {
		errMsg := fmt.Sprintf("unable to get dog by id: %v, err: %v", idString, err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	if session == nil {
		errMsg := fmt.Sprintf("invalid session returned from id: %v", id)
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, session, w)
}

func (th TrainingSessionHandler) GetAllTrainingSessionsByDogID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	deleted := r.PathValue("deleted")

	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert ID: %v to int, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	includeDeleted, _ := strconv.ParseBool(deleted)

	sessions, err := th.TrainingService.GetAllTrainingSessionsByDogID(ctx, id, includeDeleted)
	if err != nil {
		errMsg := fmt.Sprintf("unable to get training sessions for dog ID: %v, err: %v", id, err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		errMsg := fmt.Sprintf("unable to write session response err: %v", err)
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}
}

func (th TrainingSessionHandler) CreateTrainingSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var ts object.Training_Session
	if err := json.NewDecoder(r.Body).Decode(&ts); err != nil {
		errMsg := fmt.Sprintf("err decoding body from request err: %v", err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	id, err := th.TrainingService.CreateTrainingSession(ctx, ts)
	if err != nil {
		errMsg := fmt.Sprintf("unable to create training session from provided session: %+v, err: %v", ts, err)
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, id, w)
}

func (th TrainingSessionHandler) UpdateTrainingSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert ID: %v to integer, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	var ts object.Training_Session
	if err := json.NewDecoder(r.Body).Decode(&ts); err != nil {
		errMsg := fmt.Sprintf("invalid session body for update err: %v", err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	ts.ID = id

	updatedSession, err := th.TrainingService.UpdateTrainingSession(ctx, ts)
	if err != nil {
		errMsg := fmt.Sprintf("unable to update training session: %+v, err: %v", ts, err)

		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}

		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, updatedSession, w)
}

func (th TrainingSessionHandler) DeleteTrainingSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert ID: %v to integer, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	dErr := th.TrainingService.DeleteTrainingSession(ctx, id)
	if dErr != nil {
		errMsg := fmt.Sprintf("error deleting training session at ID: %v, err: %v", id, err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	successResponse := fmt.Sprintf("successful deletion of training session at ID: %v", id)
	helper.SuccessResponse(http.StatusOK, successResponse, w)
}
