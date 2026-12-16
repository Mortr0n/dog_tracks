package handler

import (
	"bytes"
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

func TestCreateTrainingType(t *testing.T) {
	r := repository.NewTrainingTypeRepositoryFake()
	s := service.NewTrainingTypeService(r)
	h := NewTrainingTypeHandler(s)

	expectedType := object.Training_Type{
		ID:          2,
		Name:        "Test Create Type",
		Description: "Test Create Type Description",
	}

	expectedTypeBytes, err := json.Marshal(expectedType)
	if err != nil {
		t.Fatalf("unable to marshal expected type bytes err: %v", err)
	}

	typeBytesBody := bytes.NewReader(expectedTypeBytes)

	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("POST", "/api/trainingtype", typeBytesBody)

	before := time.Now()
	h.CreateTrainingType(recorder, request)
	after := time.Now()

	expectedStatus := http.StatusOK
	if recorder.Code != expectedStatus {
		t.Errorf("invalid http status got: %v expected: %v", recorder.Code, expectedStatus)
	}

	var response struct {
		Status   int
		Response int
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("unable to decode response body err: %v", err)
	}

	if response.Status != expectedStatus {
		t.Errorf("invalid http status got: %v expected: %v", response.Status, expectedStatus)
	}

	expectedType.ID = response.Response
	createdType := r.TrainingTypeMap[expectedType.ID]
	if createdType.CreatedAt.Before(before) ||
		createdType.UpdatedAt.Before(before) ||
		createdType.CreatedAt.After(after) ||
		createdType.UpdatedAt.After(after) {
		t.Errorf("invalid create or update time for type expected between %v and %v and got %+v", before, after, createdType)
	}

	expectedType.CreatedAt = createdType.CreatedAt
	expectedType.CreatedBy = userId
	expectedType.UpdatedAt = createdType.UpdatedAt
	expectedType.UpdatedBy = userId

	if !reflect.DeepEqual(expectedType, createdType) {
		helper.ObjectCheckFormatter(t, expectedType, createdType)
	}
}

func TestUpdateTrainingType(t *testing.T) {
	r := repository.NewTrainingTypeRepositoryFake()
	s := service.NewTrainingTypeService(r)
	h := NewTrainingTypeHandler(s)

	expectedType := object.Training_Type{
		ID:          2,
		Name:        "Test Update Type",
		Description: "Test Update Type Description",
	}

	expectedTypeBytes, err := json.Marshal(expectedType)
	if err != nil {
		t.Fatalf("unable to marshal expected type bytes err: %v", err)
	}

	bodyBytes := bytes.NewReader(expectedTypeBytes)

	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("PATCH", "/api/trainingtype", bodyBytes)

	expectedTypeID := strconv.Itoa(expectedType.ID)
	request.SetPathValue("id", expectedTypeID)

	before := time.Now()
	h.UpdateTrainingType(recorder, request)
	after := time.Now()

	expectedStatus := http.StatusOK
	if recorder.Code != expectedStatus {
		t.Errorf("invalid http status expected: %v, got %v", expectedStatus, recorder.Code)
	}

	var response struct {
		Status   int
		Response object.Training_Type
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("unable to decode response err: %v", err)
	}

	updatedType := response.Response
	if updatedType.UpdatedAt.Before(before) ||
		updatedType.UpdatedAt.After(after) {
		t.Errorf("incorrect time of update expected between %v and %v got: %v", before, after, updatedType.UpdatedAt)
	}

	if updatedType.UpdatedBy != userId {
		t.Errorf("invalid update user expected: %v got %v", userId, updatedType.UpdatedBy)
	}

	expectedType.CreatedAt = updatedType.CreatedAt
	expectedType.CreatedBy = updatedType.UpdatedBy
	expectedType.UpdatedAt = updatedType.UpdatedAt
	expectedType.UpdatedBy = updatedType.UpdatedBy

	if !reflect.DeepEqual(expectedType, updatedType) {
		helper.ObjectCheckFormatter(t, expectedType, updatedType)
	}
}

func TestDeleteTrainingType(t *testing.T) {
	r := repository.NewTrainingTypeRepositoryFake()
	s := service.NewTrainingTypeService(r)
	h := NewTrainingTypeHandler(s)

	idToDelete := 3

	recorder := httptest.NewRecorder()

	requestURL := fmt.Sprintf("/api/trainingtype/%v", idToDelete)
	request := httptest.NewRequest("DELETE", requestURL, nil)
	idString := strconv.Itoa(idToDelete)
	request.SetPathValue("id", idString)

	h.DeleteTrainingType(recorder, request)

	expectedStatus := http.StatusOK
	if expectedStatus != recorder.Code {
		t.Errorf("unexpected http status got: %v, expected: %v", recorder.Code, expectedStatus)
	}

	var response struct {
		Status   int
		Response string
	}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("unable to decode response body err: %v", err)
	}

	if response.Status != expectedStatus {
		t.Errorf("unexpected http status got: %v, expected: %v", response.Status, expectedStatus)
	}

	expectedResponse := fmt.Sprintf("successful deletion of training type ID: %v", idString)
	if response.Response != expectedResponse {
		t.Errorf("invalid success msg expected: %v got: %v", expectedResponse, response.Response)
	}
}
