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

type TrainingTypeHandler struct {
	TrainingTypeService service.TrainingTypeService
}

func NewTrainingTypeHandler(s service.TrainingTypeService) TrainingTypeHandler {
	return TrainingTypeHandler{
		TrainingTypeService: s,
	}
}

func (tth TrainingTypeHandler) GetTrainingTypeByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	deletedString := r.PathValue("deleted")

	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert id: %v to int, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	includeDeleted, err := strconv.ParseBool(deletedString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to parse bool from given string: %v, err: %v", deletedString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	tType, err := tth.TrainingTypeService.GetTrainingTypeByID(ctx, id, includeDeleted)
	if err != nil {
		errMsg := fmt.Sprintf("unable to get training type by id: %v, err: %v", idString, err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	if tType == nil {
		errMsg := "invalid type found"
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, tType, w)
}

func (tth TrainingTypeHandler) GetAllTrainingTypes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	deletedString := r.PathValue("deleted")

	includeDeleted, err := strconv.ParseBool(deletedString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to parse deleted bool from given string %v, err: %v", deletedString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	tTypes, err := tth.TrainingTypeService.GetAllTrainingTypes(ctx, includeDeleted)
	if err != nil {
		errMsg := fmt.Sprintf("unable to retrieve training types err: %v", err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, tTypes, w)
}

func (tth TrainingTypeHandler) CreateTrainingType(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var tType object.Training_Type
	if err := json.NewDecoder(r.Body).Decode(&tType); err != nil {
		errMsg := fmt.Sprintf("unable to decode training type from request err: %v", err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	id, err := tth.TrainingTypeService.CreateTrainingType(ctx, tType)
	if err != nil {
		errMsg := fmt.Sprintf("error during training type creation err: %v", err)
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, id, w)
}

func (tth TrainingTypeHandler) UpdateTrainingType(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var tType object.Training_Type
	if err := json.NewDecoder(r.Body).Decode(&tType); err != nil {
		errMsg := fmt.Sprintf("unable to decode training type from request  err: %v", err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert id string :%v to int, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	tType.ID = id

	updatedType, err := tth.TrainingTypeService.UpdateTrainingType(ctx, tType)
	if err != nil {
		errMsg := fmt.Sprintf("error during type update err: %v", err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	helper.SuccessResponse(http.StatusOK, updatedType, w)
}

func (tth TrainingTypeHandler) DeleteTrainingType(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		errMsg := fmt.Sprintf("unable to convert id: %v to int, err: %v", idString, err)
		helper.ErrorResponse(http.StatusBadRequest, errMsg, w)
		return
	}

	if err := tth.TrainingTypeService.DeleteTrainingType(ctx, id); err != nil {
		errMsg := fmt.Sprintf("server error deleting Training Type, err: %v", err)
		if errors.Is(err, helper.ErrNotFound) {
			helper.ErrorResponse(http.StatusNotFound, errMsg, w)
			return
		}
		helper.ErrorResponse(http.StatusInternalServerError, errMsg, w)
		return
	}

	delMsg := fmt.Sprintf("successful deletion of training type ID: %v", id)
	helper.SuccessResponse(http.StatusOK, delMsg, w)
}
