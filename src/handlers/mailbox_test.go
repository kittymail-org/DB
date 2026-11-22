package handlers_test

import (
	"encoding/json"
	"fmt"
	"kittymail-database/models"
	"kittymail-database/testutil"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCreateMailbox(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPost, "/mailbox/create", strings.NewReader(`{"owner_id": `+strconv.Itoa(int(testUser.ID))+`, "name": "test"}`))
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
	req := httptest.NewRequest(http.MethodGet, "/mailbox/list/"+strconv.Itoa(int(testUser.ID)), strings.NewReader(``))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var result []struct {
		ID          uint   `json:"id"`
		OwnerID     uint   `json:"owner_id"`
		Name        string `json:"name"`
		UIDNext     uint32 `json:"uidnext"`
		UIDValidity uint32 `json:"uidvalidity"`
		NumOfMails  int    `json:"num_of_mails"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result) != 1 || result[0].Name != "test" || result[0].NumOfMails != 0 {
		t.Fatalf("expected only test, got %+v. All data: %+v", result[0].Name, result)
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
		ID          uint   `json:"id"`
		OwnerID     uint   `json:"owner_id"`
		Name        string `json:"name"`
		UIDNext     uint32 `json:"uidnext"`
		UIDValidity uint32 `json:"uidvalidity"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result.Name != "test2" || result.OwnerID != testUser.ID || result.UIDNext != 0 || result.UIDValidity != 0 {
		t.Fatalf("invalid data in response. Data: %+v", result)
	}
}

func TestSetName(t *testing.T) {
	db := testutil.GetTestDB(t)

	mailbox := createMailTestMailbox(t, db)

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPatch, "/mailbox/set-name",
		strings.NewReader(`{"mailbox_id": `+strconv.Itoa(int(mailbox.ID))+`, "name": "new_name_test"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var res models.Mailbox
	if err := db.Where("id = ?", mailbox.ID).First(&res).Error; err != nil {
		t.Fatalf("failed to find mailbox: %v", err)
	}

	if res.Name != "new_name_test" {
		t.Fatalf("expected mailbox name %q, got %q", "new_name_test", res.Name)
	}
}

func TestCopyMail(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	mailbox, err := testutil.CreateTestMailbox(db, testUser.ID, "test")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	mailboxRec, err := testutil.CreateTestMailbox(db, testUser.ID, "test_rec")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	mail, err := testutil.CreateTestMail(db)
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	_, err = testutil.JoinMailAndMailbox(db, mail.ID, mailbox.ID)
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPost, "/mailbox/copy-mail",
		strings.NewReader(`{"mail_id": `+strconv.Itoa(int(mail.ID))+`, "reciving_mailbox_id": `+strconv.Itoa(int(mailboxRec.ID))+`, "current_mailbox_id": `+strconv.Itoa(int(mailbox.ID))+`}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var relation models.MailToMailbox
	if err := db.Where("mailbox_id = ? AND mail_id = ?", mailboxRec.ID, mail.ID).First(&relation).Error; err != nil {
		t.Fatalf("failed to find relation: %v", err)
	}
}

func TestSetMailboxFlags(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	mailbox, err := testutil.CreateTestMailbox(db, testUser.ID, "test")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodPatch, "/mailbox/set-flags",
		strings.NewReader(`{"mailbox_id": `+strconv.Itoa(int(mailbox.ID))+`, "flags": ["test"]}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	if err := db.First(&mailbox, mailbox.ID).Error; err != nil {
		t.Fatalf("failed to refresh variable mailbox")
	}

	if len(mailbox.Flags) != 1 || mailbox.Flags[0] != "test" {
		t.Fatalf("expected flag test, got %+v", mailbox.Flags)
	}
}

func TestGetMailboxFlags(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)
	mailbox.Flags = []string{"Seen", "Flagged"}
	if err := db.Save(mailbox).Error; err != nil {
		t.Fatalf("failed to set mailbox flags: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/mailbox/flags/%d", mailbox.ID), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct{
		Flags []string `json:"flags"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result.Flags) != 2 || result.Flags[0] != "Seen" || result.Flags[1] != "Flagged" {
		t.Fatalf("response flags = %+v, want [Seen Flagged]", result)
	}
}


func TestDeleteMailbox(t *testing.T) {
	db := testutil.GetTestDB(t)
	user, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	mailbox, err := testutil.CreateTestMailbox(db, user.ID, "delete-test")
	if err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	if _, err := testutil.JoinMailAndMailbox(db, 999999, mailbox.ID); err != nil {
		t.Fatalf("failed to associate mail with mailbox: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodDelete,
		"/mailbox/delete/"+strconv.Itoa(int(mailbox.ID)), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var mailboxCount int64
	if err := db.Model(&models.Mailbox{}).Where("id = ?", mailbox.ID).Count(&mailboxCount).Error; err != nil {
		t.Fatalf("failed to check mailbox deletion: %v", err)
	}
	if mailboxCount != 0 {
		t.Fatalf("expected mailbox %d to be deleted, found %d records", mailbox.ID, mailboxCount)
	}

	var relationCount int64
	if err := db.Model(&models.MailToMailbox{}).Where("mailbox_id = ?", mailbox.ID).Count(&relationCount).Error; err != nil {
		t.Fatalf("failed to check mail relation deletion: %v", err)
	}
	if relationCount != 0 {
		t.Fatalf("expected mail relations for mailbox %d to be deleted, found %d", mailbox.ID, relationCount)
	}
}
