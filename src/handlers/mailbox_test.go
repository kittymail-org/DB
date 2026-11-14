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

func TestGetMailboxes(t *testing.T) {
	db := testutil.GetTestDB(t)

	const owner uint = 987654321
	const otherOwner uint = owner + 1
	if err := db.Where("owner IN ?", []uint{owner, otherOwner}).Delete(&models.Mailbox{}).Error; err != nil {
		t.Fatalf("failed to clear test mailboxes: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Where("owner IN ?", []uint{owner, otherOwner}).Delete(&models.Mailbox{}).Error; err != nil {
			t.Errorf("failed to clean up test mailboxes: %v", err)
		}
	})
	if err := db.Create(&[]models.Mailbox{
		{Owner: owner, Name: "first"},
		{Owner: otherOwner, Name: "other"},
	}).Error; err != nil {
		t.Fatalf("failed to create test mailboxes: %v", err)
	}

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPost, "/mailbox/list", strings.NewReader(`{"userID":987654321}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct {
		Data []models.Mailbox `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result.Data) != 1 || result.Data[0].Name != "first" {
		t.Fatalf("expected only first@example.com, got %+v", result.Data)
	}
}

func TestMailboxInfo(t *testing.T) {
	db := testutil.GetTestDB(t)

	mailbox := models.Mailbox{Owner: 1, Name: "test", UIDNext: 1, UIDValidity: 1}
	if err := db.Create(&mailbox).Error; err != nil {
		t.Fatalf("faild to create mailbox")
	}
	t.Cleanup(func() {
		if err := db.Where("owner = ?", 1).Delete(&models.Mailbox{}).Error; err != nil {
			t.Fatalf("failed to clean up after TestMailboxInfo: %v", err.Error())
		}
	})

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodGet, "/mailbox/info/"+strconv.Itoa(int(mailbox.ID)), strings.NewReader(``))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var res models.Mailbox
	if err := json.Unmarshal(response.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if res.Name != "test" || res.Owner != 1 || res.UIDNext != 1 || res.UIDValidity != 1 {
		t.Fatalf("invalid data in response")
	}
}
