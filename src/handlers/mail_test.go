package handlers_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"kittymail-database/handlers"
	"kittymail-database/models"
	"kittymail-database/testutil"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestStoreMail(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)

	router := testutil.GetTestRouter(db)
	requestBody := fmt.Sprintf(
		`{"from":"sender@example.com","to":["recipient@example.com"],"raw":"dGVzdCByYXc=","flags":["Seen"],"mailbox_id":%d}`,
		mailbox.ID,
	)
	req := httptest.NewRequest(http.MethodPost, "/mail/create", strings.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct {
		ID uint `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	var stored models.Mail
	if err := db.First(&stored, result.ID).Error; err != nil {
		t.Fatalf("failed to load stored mail: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Where("mail_id = ?", stored.ID).Delete(&models.MailToMailbox{}).Error; err != nil {
			t.Errorf("failed to clean up mail association: %v", err)
		}
		if err := db.Unscoped().Delete(&stored).Error; err != nil {
			t.Errorf("failed to clean up test mail: %v", err)
		}
	})
	if stored.From != "sender@example.com" || len(stored.To) != 1 || stored.To[0] != "recipient@example.com" || string(stored.Raw) != "test raw" {
		t.Errorf("stored mail = (from %q, to %q, raw %q), want (sender@example.com, recipient@example.com, test raw)",
			stored.From, stored.To, stored.Raw)
	}
	var association models.MailToMailbox
	if err := db.Where("mail_id = ? AND mailbox_id = ?", stored.ID, mailbox.ID).
		First(&association).Error; err != nil {
		t.Errorf("failed to find mail-to-mailbox association: %v", err)
	}

	var updatedMailbox models.Mailbox
	if err := db.First(&updatedMailbox, mailbox.ID).Error; err != nil {
		t.Fatalf("failed to reload mailbox: %v", err)
	}
	if updatedMailbox.UIDNext != 1 {
		t.Errorf("mailbox UIDNext = %d, want 1", updatedMailbox.UIDNext)
	}
}

func TestStoreMailRejectsUnknownMailbox(t *testing.T) {
	db := getMailTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/mail/create",
		strings.NewReader(`{"from":"sender@example.com","to":["recipient@example.com"],"mailbox_id":999999999}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, response.Code, response.Body.String())
	}
}

func TestStoreMailByAdress(t *testing.T) {
	db := getMailTestDB(t)
	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	users := []models.User{
		{Name: "first-" + suffix, Password: []byte("test")},
		{Name: "second-" + suffix, Password: []byte("test")},
	}
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}
	}
	mailboxes := []models.Mailbox{
		{Owner: users[0].ID, Name: "inbox"},
		{Owner: users[1].ID, Name: "inbox"},
	}
	for i := range mailboxes {
		if err := db.Create(&mailboxes[i]).Error; err != nil {
			t.Fatalf("failed to create test mailbox: %v", err)
		}
	}
	var mailIDs []uint
	t.Cleanup(func() {
		if err := db.Where("mail_id IN ?", mailIDs).Delete(&models.MailToMailbox{}).Error; err != nil {
			t.Errorf("failed to clean up mail associations: %v", err)
		}
		if err := db.Unscoped().Where("id IN ?", mailIDs).Delete(&models.Mail{}).Error; err != nil {
			t.Errorf("failed to clean up test mails: %v", err)
		}
		if err := db.Unscoped().Where("id IN ?", []uint{mailboxes[0].ID, mailboxes[1].ID}).Delete(&models.Mailbox{}).Error; err != nil {
			t.Errorf("failed to clean up test mailboxes: %v", err)
		}
		if err := db.Unscoped().Where("id IN ?", []uint{users[0].ID, users[1].ID}).Delete(&models.User{}).Error; err != nil {
			t.Errorf("failed to clean up test users: %v", err)
		}
	})

	router := testutil.GetTestRouter(db)
	scheduledAt := time.Now().Add(time.Hour).Truncate(time.Microsecond)
	body, err := json.Marshal(handlers.MailRequestByAdress{
		From:        "sender-" + suffix + "@example.com",
		To:          []string{users[0].Name, users[1].Name},
		Raw:         []byte("test message"),
		Flags:       []string{"Seen"},
		ScheduledAt: &scheduledAt,
	})
	if err != nil {
		t.Fatalf("failed to encode request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mail/create-by-adress", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var result struct {
		IDs []uint `json:"ids"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result.IDs) != 2 {
		t.Fatalf("expected 2 stored mail IDs, got %v", result.IDs)
	}
	mailIDs = result.IDs

	for i, mailbox := range mailboxes {
		var stored models.Mail
		if err := db.First(&stored, mailIDs[i]).Error; err != nil {
			t.Fatalf("failed to load mail for %q: %v", mailbox.Name, err)
		}
		if stored.From != "sender-"+suffix+"@example.com" || string(stored.Raw) != "test message" ||
			len(stored.To) != 2 || stored.To[i] != users[i].Name {
			t.Errorf("stored mail for %q has unexpected content: %+v", mailbox.Name, stored)
		}
		if !stored.ScheduledAt.Equal(scheduledAt.Truncate(time.Microsecond)) {
			t.Errorf("scheduled_at for %q = %v, want %v", mailbox.Name, stored.ScheduledAt, scheduledAt.Truncate(time.Microsecond))
		}

		var association models.MailToMailbox
		if err := db.Where("mail_id = ? AND mailbox_id = ?", stored.ID, mailbox.ID).
			First(&association).Error; err != nil {
			t.Errorf("mail %d is not associated with mailbox %d: %v", stored.ID, mailbox.ID, err)
		}

		var updatedMailbox models.Mailbox
		if err := db.First(&updatedMailbox, mailbox.ID).Error; err != nil {
			t.Fatalf("failed to reload mailbox %q: %v", mailbox.Name, err)
		}
		if updatedMailbox.UIDNext != 1 {
			t.Errorf("UIDNext for %q = %d, want 1", mailbox.Name, updatedMailbox.UIDNext)
		}
	}
}

func TestGetMails(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)
	otherMailbox := createMailTestMailbox(t, db)
	mail := createMailForMailbox(t, db, mailbox, 42, models.Mail{
		From: "sender@example.com",
		To:   []string{"recipient@example.com"},
		Raw:  []byte("first"),
	})
	secondMail := createMailForMailbox(t, db, mailbox, 43, models.Mail{
		From: "sender@example.com",
		To:   []string{"recipient@example.com"},
		Raw:  []byte("second"),
	})
	createMailForMailbox(t, db, otherMailbox, 1, models.Mail{
		From: "other@example.com",
		To:   []string{"other@example.com"},
		Raw:  []byte("other"),
	})

	router := gin.New()
	router.GET("/mail/list/:mailboxID/:offset/:limit", handlers.NewHandlers(db).GetMails)
	req := httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/mail/list/%d/0/10", mailbox.ID), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result []struct {
		ID          uint      `json:"id"`
		UID         uint      `json:"uid"`
		From        string    `json:"from"`
		To          []string  `json:"to"`
		Raw         []byte    `json:"raw"`
		ScheduledAt time.Time `json:"scheduled_at"`
		Flags       []string  `json:"flags"`
		CreatedAt   time.Time `json:"created_at"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result) != 2 || result[0].ID != mail.ID || result[1].ID != secondMail.ID {
		t.Fatalf("expected mails %d and %d, got %+v", mail.ID, secondMail.ID, result)
	}
	if result[0].UID != 42 {
		t.Fatalf("response mail UID = %d, want 42", result[0].UID)
	}
	if result[1].UID != 43 {
		t.Fatalf("second response mail UID = %d, want 43", result[1].UID)
	}
}

func TestGetMailInfo(t *testing.T) {
	db := getMailTestDB(t)
	mail := createMailTestRecord(t, db, models.Mail{
		From: "sender@example.com",
		To:   []string{"recipient@example.com"},
		Raw:  []byte("message"),
	})

	router := gin.New()
	router.GET("/mail/info/:mailID", handlers.NewHandlers(db).GetMailInfo)
	req := httptest.NewRequest(http.MethodGet,
		"/mail/info/"+strconv.FormatUint(uint64(mail.ID), 10), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var result models.Mail
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if result.ID != mail.ID {
		t.Fatalf("response mail ID = %d, want %d", result.ID, mail.ID)
	}
}

func TestSetFlags(t *testing.T) {
	db := testutil.GetTestDB(t)

	testUser, err := testutil.CreateTestUser(db)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	mailbox, err := testutil.CreateTestMailbox(db, testUser.ID, "test")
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
	req := httptest.NewRequest(http.MethodPatch, "/mail/set-flags",
		strings.NewReader(`{"mail_id": `+strconv.Itoa(int(mail.ID))+`, "mailbox_id": `+strconv.Itoa(int(mailbox.ID))+`, "flags": ["test"]}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var relation models.MailToMailbox
	if err := db.Where("mailbox_id = ? AND mail_id = ?", mailbox.ID, mail.ID).First(&relation).Error; err != nil {
		t.Fatalf("failed to find relation: %v", err)
	}

	if len(relation.Flags) != 1 || relation.Flags[0] != "test" {
		t.Fatalf("expected flag test, got %+v", relation.Flags)
	}
}

func TestGetFlags(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)
	mail := createMailForMailbox(t, db, mailbox, 1, models.Mail{
		From: "sender@example.com",
		To:   []string{"recipient@example.com"},
		Raw:  []byte("message"),
	})

	if err := db.Model(&models.MailToMailbox{}).
		Where("mail_id = ? AND mailbox_id = ?", mail.ID, mailbox.ID).
		Select("Flags").
		Updates(&models.MailToMailbox{Flags: []string{"Seen", "Flagged"}}).Error; err != nil {
		t.Fatalf("failed to set test flags: %v", err)
	}

	defer testutil.CleanUp(db)

	router := testutil.GetTestRouter(db)
	req := httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/mail/flags/%d/%d", mail.ID, mailbox.ID), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result struct {
		Flags []string `json:"flags"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result.Flags) != 2 || result.Flags[0] != "Seen" || result.Flags[1] != "Flagged" {
		t.Fatalf("response flags = %+v, want [Seen Flagged]", result.Flags)
	}
}

func TestGetFlagsNotFound(t *testing.T) {
	db := getMailTestDB(t)
	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/mail/flags/999999999/999999999", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, response.Code, response.Body.String())
	}
}

func TestScheduledMail(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)
	scheduledAt := time.Now().Add(time.Hour).Truncate(time.Microsecond)
	mail := createMailForMailbox(t, db, mailbox, 1, models.Mail{
		From:        "sender@example.com",
		To:          []string{"recipient@example.com"},
		Raw:         []byte("message"),
		ScheduledAt: &scheduledAt,
	})

	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/mail/scheduled-mails/5", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var result []struct {
		ID          uint       `json:"id"`
		ScheduledAt *time.Time `json:"scheduled_at"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 scheduled mail, got %d", len(result))
	}
	if result[0].ID != mail.ID {
		t.Fatalf("response mail ID = %d, want %d", result[0].ID, mail.ID)
	}
	if result[0].ScheduledAt == nil || !result[0].ScheduledAt.Equal(scheduledAt) {
		t.Fatalf("response scheduled_at = %v, want %v", result[0].ScheduledAt, scheduledAt)
	}
}

func TestDeleteMail(t *testing.T) {
	db := getMailTestDB(t)
	mailbox := createMailTestMailbox(t, db)
	mail := createMailForMailbox(t, db, mailbox, 1, models.Mail{
		From: "sender@example.com",
		To:   []string{"recipient@example.com"},
		Raw:  []byte("message"),
	})

	router := testutil.GetTestRouter(db)

	req := httptest.NewRequest(http.MethodDelete,
		"/mail/delete/"+strconv.FormatUint(uint64(mail.ID), 10), nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}
	if err := db.First(&models.Mail{}, mail.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected mail to be deleted, got error %v", err)
	}
}

func getMailTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.GetTestDB(t)
	if err := db.AutoMigrate(&models.User{}, &models.Mail{}, &models.Mailbox{}, &models.MailToMailbox{}); err != nil {
		t.Fatalf("failed to migrate mail tables: %v", err)
	}
	return db
}

func createMailTestMailbox(t *testing.T, db *gorm.DB) models.Mailbox {
	t.Helper()
	mailbox := models.Mailbox{
		Owner: 987654321,
		Name:  "mail-test",
	}
	if err := db.Create(&mailbox).Error; err != nil {
		t.Fatalf("failed to create test mailbox: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Where("mailbox_id = ?", mailbox.ID).Delete(&models.MailToMailbox{}).Error; err != nil {
			t.Errorf("failed to clean up mailbox associations: %v", err)
		}
		if err := db.Unscoped().Delete(&mailbox).Error; err != nil {
			t.Errorf("failed to clean up test mailbox: %v", err)
		}
	})
	return mailbox
}

func createMailTestRecord(t *testing.T, db *gorm.DB, mail models.Mail) models.Mail {
	t.Helper()
	if err := db.Create(&mail).Error; err != nil {
		t.Fatalf("failed to create test mail: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Where("mail_id = ?", mail.ID).Delete(&models.MailToMailbox{}).Error; err != nil {
			t.Errorf("failed to clean up mail associations: %v", err)
		}
		if err := db.Unscoped().Delete(&mail).Error; err != nil {
			t.Errorf("failed to clean up test mail: %v", err)
		}
	})
	return mail
}

func createMailForMailbox(t *testing.T, db *gorm.DB, mailbox models.Mailbox, uid uint32, mail models.Mail) models.Mail {
	t.Helper()
	mail = createMailTestRecord(t, db, mail)
	if err := db.Create(&models.MailToMailbox{
		MailID:    mail.ID,
		MailboxID: mailbox.ID,
		UID:       uid,
	}).Error; err != nil {
		t.Fatalf("failed to associate test mail with mailbox: %v", err)
	}
	return mail
}
