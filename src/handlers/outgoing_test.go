package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kittymail-database/handlers"
	"kittymail-database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestSaveDraft(t *testing.T) {
	db := getTestDB(t)
	if err := db.AutoMigrate(&models.Outgoing{}); err != nil {
		t.Fatalf("failed to migrate outgoing table: %v", err)
	}

	title := "SaveDraft test " + time.Now().Format(time.RFC3339Nano)
	t.Cleanup(func() {
		if err := db.Unscoped().Where("title = ?", title).Delete(&models.Outgoing{}).Error; err != nil {
			t.Errorf("failed to delete test draft: %v", err)
		}
	})

	requestBody, err := json.Marshal(struct {
		From   string `json:"From"`
		To     string `json:"To"`
		Title  string `json:"Title"`
		Body   string `json:"Body"`
	}{
		From:   "sender@127.0.0.1:8082",
		To:     "recipient@127.0.0.1:8082",
		Title:  title,
		Body:   "Draft body",
	})
	if err != nil {
		t.Fatalf("failed to encode draft: %v", err)
	}

	response := saveDraftRequest(db, string(requestBody))
	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	var stored models.Outgoing
	if err := db.Where("title = ?", title).First(&stored).Error; err != nil {
		t.Fatalf("draft was not saved: %v", err)
	}
	if stored.From != "sender@127.0.0.1:8082" || stored.To != "recipient@127.0.0.1:8082" ||
		stored.Body != "Draft body" || stored.IsSend {
		t.Fatalf("stored draft = %+v, want the submitted unsent draft", stored)
	}
}

func TestSaveDraftRejectsMalformedJSON(t *testing.T) {
	response := saveDraftRequest(getTestDB(t), "{")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, response.Code, response.Body.String())
	}
}

func TestSaveDraftRejectsSentMail(t *testing.T) {
	db := getTestDB(t)
	if err := db.AutoMigrate(&models.Outgoing{}); err != nil {
		t.Fatalf("failed to migrate outgoing table: %v", err)
	}

	title := "Rejected sent mail " + time.Now().Format(time.RFC3339Nano)
	response := saveDraftRequest(db, `{"From":"sender@127.0.0.1;8082","Title":"`+title+`","IsSend":true}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, response.Code, response.Body.String())
	}

	var count int64
	if err := db.Model(&models.Outgoing{}).Where("title = ?", title).Count(&count).Error; err != nil {
		t.Fatalf("failed to check rejected draft: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected rejected draft not to be saved, found %d rows", count)
	}
}

func saveDraftRequest(db *gorm.DB, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/draft", strings.NewReader(body))
	context.Request.Header.Set("Content-Type", "application/json")

	handlers.NewHandlers(db).SaveDraft(context)
	return response
}
