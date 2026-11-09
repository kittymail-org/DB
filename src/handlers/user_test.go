package handlers_test

import (
	// "encoding/json"
	// "io"
	// "net/http"
	// "net/http/httptest"
	// "strconv"
	// "strings"
	"testing"
	
	"kittymail-database/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TODO Make each test independent
// TODO Load only the required endpoints?

func getTestDB(t *testing.T) *gorm.DB {
	// TODO Load DSN from environment
	db, err := gorm.Open(postgres.Open("host=localhost user=APP password=APP dbname=APP port=5432 sslmode=disable"), &gorm.Config{
		DryRun:               false,
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	return db
}

func getTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	handlers := handlers.NewHandlers(db)
	handlers.Load(router)
	return router
}

// func TestRegisterUserRejectsMalformedJSON(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader("{"))
// 	req.Header.Set("Content-Type", "application/json")

// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusBadRequest {
// 		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
// 	}
// }

// var userID int

// func TestRegisterUser(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader(`{"email":"test@example.com","password":"c2VjcmV0"}`))
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusOK {
// 		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
// 	}
// 	body, error := io.ReadAll(response.Body)
// 	if error != nil {
// 		t.Fatalf("failed to read response body: %v", error)
// 	}
// 	var result struct {
// 		ID int
// 	}
// 	if err := json.Unmarshal(body, &result); err != nil {
// 		t.Fatalf("failed to decode response body: %v", err)
// 	}
// 	userID = result.ID
// 	t.Logf("registered user ID: %d", userID)
// }

// func TestRegisterUserDuplicate(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader(`{"email":"test@example.com","password":"c2VjcmV0"}`))
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusNotAcceptable {
// 		t.Fatalf("expected status %d, got %d", http.StatusNotAcceptable, response.Code)
// 	}
// }

// func TestIfExistsEmails(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodPost, "/user/exists?Email=test@example.com", nil)
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusOK {
// 		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
// 	}
// }

// func TestIfExistsEmailsNotFound(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodPost, "/user/exists?Email=nonexistent@example.com", nil)
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusNotFound {
// 		t.Fatalf("expected status %d, got %d", http.StatusNotFound, response.Code)
// 	}
// }

// func TestGetUser(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodGet, "/user/get?Email=test@example.com", nil)
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusOK {
// 		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
// 	}
// }

// func TestDeleteUser(t *testing.T) {
// 	db := getTestDB(t)
// 	router := getTestRouter(db)

// 	req := httptest.NewRequest(http.MethodDelete, "/user/delete/"+strconv.Itoa(userID), nil)
// 	req.Header.Set("Content-Type", "application/json")
// 	response := httptest.NewRecorder()

// 	router.ServeHTTP(response, req)

// 	if response.Code != http.StatusOK {
// 		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
// 	}
// }

// func TestCleanupUser(t *testing.T) {
// 	db := getTestDB(t)
// 	db.Exec("DELETE FROM users")
// }
