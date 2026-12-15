package handler

import (
	"dog_tracks/helper"
	"dog_tracks/object"
	"dog_tracks/repository"
	"dog_tracks/service"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
	"time"
)

var createupdateTestTime = time.Date(2026, time.October, 28, 11, 0, 0, 0, time.UTC)

func TestGetTrainingTypeByID(t *testing.T) {
	receivedID := 0
	testID := 2
	expectedType := object.Training_Type{
		ID:          2,
		Name:        "Test Type",
		Description: "Test Type Description",
		CreatedAt:   createupdateTestTime,
		CreatedBy:   userId,
		UpdatedAt:   createupdateTestTime,
		UpdatedBy:   userId,
		DeletedAt:   nil,
		DeletedBy:   nil,
	}
	r := repository.NewTrainingTypeRepositoryFake()

	r.GetTrainingTypeByIDFunc = func(id int, includeDeleted bool) (*object.Training_Type, error) {
		receivedID = id
		result := expectedType
		return &result, nil
	}

	s := service.NewTrainingTypeService(r)
	h := NewTrainingTypeHandler(s)

	includeDeleted := false

	// expectedType := r.TrainingTypeMap[testID]

	recorder := httptest.NewRecorder()

	requestURL := fmt.Sprintf("/api/trainingtype/%v/%v", testID, includeDeleted)
	request := httptest.NewRequest("GET", requestURL, nil)

	request.SetPathValue("id", strconv.Itoa(testID))
	request.SetPathValue("deleted", strconv.FormatBool(includeDeleted))

	h.GetTrainingTypeByID(recorder, request)

	expectedStatus := http.StatusOK
	if recorder.Code != expectedStatus {
		t.Errorf("unexpected status received: %v, expected: %v", recorder.Code, expectedStatus)
	}

	var response struct {
		Status   int
		Response object.Training_Type
	}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("unable to decode response err: %v", err)
	}

	if response.Status != expectedStatus {
		t.Errorf("unexpected status received: %v, expected: %v", response.Status, expectedStatus)
	}

	if receivedID != testID {
		t.Errorf("invalid ID received expected: %v, received: %v", testID, receivedID)
	}

	contentType := recorder.Header().Get("content-type")
	if contentType != "application/json" {
		t.Errorf("expected application/json content-type, got: %v", contentType)
	}

	returnedType := response.Response
	if !reflect.DeepEqual(expectedType, returnedType) {
		helper.ObjectCheckFormatter(t, expectedType, returnedType)
	}
}

func TestGetAllTrainingTypes(t *testing.T) {
	r := repository.NewTrainingTypeRepositoryFake()
	s := service.NewTrainingTypeService(r)
	h := NewTrainingTypeHandler(s)

	recorder := httptest.NewRecorder()

	includeDeleted := false
	requestURL := fmt.Sprintf("/api/trainingtypes/%v", includeDeleted)
	request := httptest.NewRequest("GET", requestURL, nil)
	request.SetPathValue("deleted", "false")

	h.GetAllTrainingTypes(recorder, request)

	expectedStatus := http.StatusOK
	if recorder.Code != expectedStatus {
		t.Errorf("incorrect http status expected %v, got %v", expectedStatus, recorder.Code)
	}

	var response struct {
		Status   int
		Response []object.Training_Type
	}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("unable to decode response body err: %v", err)
	}

	if response.Status != expectedStatus {
		t.Errorf("incorrect http status expected %v, got %v", expectedStatus, response.Status)
	}

	tTypes := &response.Response
	if len(*tTypes) < 1 {
		t.Errorf("no types returned")
	}

	var seedTypes = make(map[int]object.Training_Type)
	for _, tType := range r.TrainingTypeMap {
		if tType.DeletedAt == nil {
			seedTypes[tType.ID] = tType
		}
	}

	if len(*tTypes) != len(seedTypes) {
		t.Errorf("invalide number of types returned expected: %v, got: %v", len(*tTypes), len(seedTypes))
	}

	var seenIDs = make(map[int]int)
	for _, curType := range *tTypes {
		if _, exists := seenIDs[curType.ID]; exists {
			t.Fatalf("multiple copies of same ID in returned types %v", curType)
		}
		seenIDs[curType.ID] = curType.ID
		if !reflect.DeepEqual(curType, seedTypes[curType.ID]) {
			helper.ObjectCheckFormatter(t, seedTypes[curType.ID], curType)
		}
	}
}
