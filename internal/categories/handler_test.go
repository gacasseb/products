package categories

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetAll() ([]Category, error) {
	args := m.Called()
	return args.Get(0).([]Category), args.Error(1)
}

func (m *MockRepository) Create(c *Category) error {
	args := m.Called(c)
	return args.Error(0)
}

func TestHandleGet(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	expected := []Category{{Code: "test", Name: "Test"}}
	mockRepo.On("GetAll").Return(expected, nil)

	req := httptest.NewRequest("GET", "/categories", nil)
	w := httptest.NewRecorder()

	handler.HandleGet(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp []Category
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Len(t, resp, 1)
	assert.Equal(t, "test", resp[0].Code)
}

func TestHandlePost(t *testing.T) {
	mockRepo := new(MockRepository)
	handler := NewHandler(mockRepo)

	newCat := Category{Code: "new", Name: "New"}
	mockRepo.On("Create", &newCat).Return(nil)

	body, _ := json.Marshal(newCat)
	req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.HandlePost(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

