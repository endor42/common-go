package problem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Write(c, http.StatusNotFound,
		"https://api.example.com/problems/not-found",
		"Resource not found",
		"No user with id \"123\" exists")

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))

	var response Detail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, "https://api.example.com/problems/not-found", response.Type)
	assert.Equal(t, "Resource not found", response.Title)
	assert.Equal(t, http.StatusNotFound, response.Status)
	assert.Equal(t, "No user with id \"123\" exists", response.Detail)
	assert.Empty(t, response.Instance)
}

func TestWriteWithInstance(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	WriteWithInstance(c, http.StatusBadRequest,
		"https://api.example.com/problems/validation-error",
		"Validation failed",
		"Email field is required",
		"/errors/req-12345")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))

	var response Detail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, "https://api.example.com/problems/validation-error", response.Type)
	assert.Equal(t, "Validation failed", response.Title)
	assert.Equal(t, http.StatusBadRequest, response.Status)
	assert.Equal(t, "Email field is required", response.Detail)
	assert.Equal(t, "/errors/req-12345", response.Instance)
}

func TestDetail_JSONStructure(t *testing.T) {
	detail := Detail{
		Type:   "https://api.example.com/problems/test",
		Title:  "Test Problem",
		Status: 500,
		Detail: "This is a test",
	}

	jsonBytes, err := json.Marshal(detail)
	assert.NoError(t, err)

	var unmarshaled map[string]interface{}
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	assert.NoError(t, err)

	assert.Equal(t, "https://api.example.com/problems/test", unmarshaled["type"])
	assert.Equal(t, "Test Problem", unmarshaled["title"])
	assert.Equal(t, float64(500), unmarshaled["status"])
	assert.Equal(t, "This is a test", unmarshaled["detail"])
	_, hasInstance := unmarshaled["instance"]
	assert.False(t, hasInstance, "instance should be omitted when empty")
}

func TestDetail_WithInstance_JSONStructure(t *testing.T) {
	detail := Detail{
		Type:     "https://api.example.com/problems/test",
		Title:    "Test Problem",
		Status:   500,
		Detail:   "This is a test",
		Instance: "/errors/abc-123",
	}

	jsonBytes, err := json.Marshal(detail)
	assert.NoError(t, err)

	var unmarshaled map[string]interface{}
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	assert.NoError(t, err)

	assert.Equal(t, "https://api.example.com/problems/test", unmarshaled["type"])
	assert.Equal(t, "Test Problem", unmarshaled["title"])
	assert.Equal(t, float64(500), unmarshaled["status"])
	assert.Equal(t, "This is a test", unmarshaled["detail"])
	assert.Equal(t, "/errors/abc-123", unmarshaled["instance"])
}
