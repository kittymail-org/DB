package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"kittymail.org/internal/router"
)

func getTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(postgres.Open("host=localhost user=APP password=APP dbname=APP port=5432 sslmode=disable"), &gorm.Config{
		DryRun:               false,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	return db
}

func TestRegisterUserRejectsMalformedJSON(t *testing.T) {
	r := router.New(nil)
	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	r.ServeHTTP(response, req)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestRegisterUser(t *testing.T) {
	db := getTestDB(t)
	r := router.New(db)
	req := httptest.NewRequest(http.MethodPost, "/user/register", strings.NewReader(`{"email":"test@example.com","password":"c2VjcmV0"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	r.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}

func TestDeleteUser(t *testing.T) {
	db := getTestDB(t)
	r := router.New(db)
	req := httptest.NewRequest(http.MethodDelete, "/user/delete", strings.NewReader(`{"email":"test@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}
