package handlers_test

import (
	"encoding/json"
	"kittymail-database/models"
	"kittymail-database/testutil"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCreateMailbox(t *testing.T){
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPost, "/mailbox/create", strings.NewReader(`{"ownerId": ` + strconv.Itoa(int(testUser.ID)) + `, "name": "test"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.Code, response.Body.String())
	}
}

func TestGetMailboxes(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	_, err = testutil.CreateTestMailbox(db, testUser.ID, "test")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodGet, "/mailbox/list/" + strconv.Itoa(int(testUser.ID)), strings.NewReader(``))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var result struct {
		Data []models.Mailbox `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result.Data) != 1 || result.Data[0].Name != "test" {
		t.Fatalf("expected only test, got %+v. All data: %+v", result.Data[0].Name, result.Data)
	}
}


func TestMailboxInfo(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	_, err = testutil.CreateTestMailbox(db, testUser.ID, "test")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	testMailbox2, err := testutil.CreateTestMailbox(db, testUser.ID, "test2")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodGet, "/mailbox/info/"+strconv.Itoa(int(testMailbox2.ID)), strings.NewReader(``))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct {
		Data models.Mailbox `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result.Data.Name != "test2" || result.Data.Owner != testUser.ID || result.Data.UIDNext != 0 || result.Data.UIDValidity != 0 {
		t.Fatalf("invalid data in response. Data: %+v", result)
	}
}
