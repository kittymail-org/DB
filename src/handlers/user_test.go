package handlers_test

import (
"encoding/json"
"io"
"net/http"
"net/http/httptest"
"strconv"
"strings"
"testing"

"kittymail-database/testutil"

// "github.com/gin-gonic/gin"
// "gorm.io/driver/postgres"
// "gorm.io/gorm"
// "gorm.io/gorm/logger"
// "kittymail-database/handlers"
)

func TestRegisterUserRejectsMalformedJSON(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

var userID int

func TestRegisterUser(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader(`{"email":"test@example.com","password":"c2VjcmV0"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	body, error := io.ReadAll(response.Body)
	if error != nil {
		t.Fatalf("failed to read response body: %v", error)
	}
	var result struct {
		ID int
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	userID = result.ID
	t.Logf("registered user ID: %d", userID)
}

func TestRegisterUserDuplicate(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader(`{"email":"test@example.com","password":"c2VjcmV0"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusNotAcceptable {
		t.Fatalf("expected status %d, got %d", http.StatusNotAcceptable, response.Code)
	}
}

func TestIfExistsEmails(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("Couldnt create test user: %+v", err.Error())
	}

	req := httptest.NewRequest(http.MethodGet, "/user/exists/"+testUser.Name, nil)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d. Body: %+v", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct {
		Exists bool `json:"name_exists"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if result.Exists != true {
		t.Fatalf("Expected true, got %t", result.Exists)
	}
}

func TestIfExistsEmailsNotFound(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/user/exists/nonexistent@example.com", nil)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
	}

	var result struct {
		Exists bool `json:"name_exists"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if result.Exists != false {
		t.Fatalf("Expected true, got %t", result.Exists)
	}
}

func TestGetUser(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/user/get?Email=test@example.com", nil)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}

func TestDeleteUser(t *testing.T) {
	db := testutil.GetTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodDelete, "/user/delete/"+strconv.Itoa(userID), nil)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}

func TestCleanupUser(t *testing.T) {
	db := testutil.GetTestDB(t)
	db.Exec("DELETE FROM users")
}
