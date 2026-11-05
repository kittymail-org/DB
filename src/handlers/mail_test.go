package handlers_test

import (
	"fmt"
	"kittymail-database/models"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)
var mailID uint
var userIDMail uint

func TestSetupMail(t *testing.T) {
	db := getTestDB(t)

	user := models.User{
		Email:    "test@example.com",
		Password: []byte("c2VjcmV0"),
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	userIDMail = user.ID
}


func TestStoreMail(t *testing.T) {
	db := getTestDB(t)
	router := getTestRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/mail/create",
		strings.NewReader(`{"From": "test@example.com",
							"To": "recipient@127.0.0.1:8082",
							"Title": "Test Subject",
							"Body": "Test Body"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var stored models.Mail
	if err := db.Where("title = ? AND body = ?", "Test Subject", "Test Body").First(&stored).Error; err != nil {
		t.Fatalf("mail was not stored: %v", err)
	}
	if stored.From != "test@example.com" || stored.To != "recipient@127.0.0.1:8082" {
		t.Fatalf("stored mail addresses = (%q, %q), want (%q, %q)",
			stored.From, stored.To, "test@example.com", "recipient@127.0.0.1:8082")
	}

	mailID = stored.ID
}

func TestGetMails(t *testing.T) {
		db := getTestDB(t)
		router := getTestRouter(db)

		req := httptest.NewRequest(http.MethodGet, "/mail/list/"+strconv.Itoa(int(userIDMail))+"/0/1", nil)
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)

		if response.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
		}
}

func TestGetMailInfo(t *testing.T) {
		db := getTestDB(t)
		router := getTestRouter(db)

		req := httptest.NewRequest(http.MethodGet, "/mail/info/"+strconv.Itoa(int(mailID)), nil)
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)

		fmt.Println(response.Body.String())
		if response.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
		}
}

func TestDeleteMail(t *testing.T) {
	db := getTestDB(t)

	router := getTestRouter(db)

	req := httptest.NewRequest(http.MethodDelete, "/mail/delete/"+strconv.Itoa(int(mailID)), strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	respone := httptest.NewRecorder()
	router.ServeHTTP(respone, req)

	if respone.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, respone.Code)
	}
}

func TestCleanupMail(t *testing.T) {
	db := getTestDB(t)

	if err := db.Unscoped().Where("email = ?", "test@example.com").Delete(&models.User{}).Error; err != nil {
		t.Fatalf("failed to delete test user: %v", err)
	}
	if err := db.Unscoped().Where("title = ?", "Test Subject").Delete(&models.Mail{}).Error; err != nil {
		t.Fatalf("failed to delete test mail: %v", err)
	}
}
