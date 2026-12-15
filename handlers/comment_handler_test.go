package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"homework04/auth"
	"homework04/config"
	"homework04/models"
	"homework04/router"
)

func TestCommentRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := config.OpenDatabase(filepath.Join(t.TempDir(), "comments.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		t.Fatal(err)
	}
	user := models.User{Username: "alice", Email: "alice@example.com", PasswordHash: "hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	post := models.Post{Title: "title", Content: "body", UserID: user.ID}
	other := models.Post{Title: "other", Content: "body", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	const secret = "test-secret"
	token, err := auth.GenerateToken(user.ID, secret)
	if err != nil {
		t.Fatal(err)
	}
	r := router.New(db, secret)
	request := func(method, path, body, token string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	path := fmt.Sprintf("/article/%d/comments", post.ID)
	w := request(http.MethodGet, path, "", "", 200)
	if w.Body.String() != `{"comments":[]}` {
		t.Fatalf("empty list: %s", w.Body.String())
	}
	request("GET", "/article/invalid/comments", "", "", 400)
	request("GET", "/article/99999/comments", "", "", 404)
	request("POST", path, `{"content":"hi"}`, "", 401)
	request("POST", path, `{"content":"hi"}`, "invalid", 401)
	request("POST", path, `{"content":" "}`, token, 400)
	request("POST", path, `{}`, token, 400)
	request("POST", path, `{`, token, 400)
	request("POST", "/article/0/comments", `{"content":"hi"}`, token, 400)
	request("POST", "/article/99999/comments", `{"content":"hi"}`, token, 404)
	w = request("POST", path, fmt.Sprintf(`{"content":"hello","user_id":999,"post_id":%d}`, other.ID), token, 201)
	var created struct {
		Comment models.Comment `json:"comment"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Comment.ID == 0 || created.Comment.UserID != user.ID || created.Comment.PostID != post.ID || created.Comment.Content != "hello" {
		t.Fatalf("incorrect comment: %+v", created.Comment)
	}
	request("POST", path, `{"content":"second"}`, token, 201)
	otherPath := fmt.Sprintf("/article/%d/comments", other.ID)
	w = request("GET", otherPath, "", "", 200)
	if w.Body.String() != `{"comments":[]}` {
		t.Fatalf("comments leaked to another article: %s", w.Body.String())
	}
	w = request("GET", path, "", "", 200)
	var list struct {
		Comments []models.Comment `json:"comments"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Comments) != 2 || list.Comments[0].ID != created.Comment.ID || list.Comments[1].Content != "second" {
		t.Fatalf("unexpected list: %+v", list.Comments)
	}
	request("DELETE", fmt.Sprintf("/article/%d", post.ID), "", token, 204)
	request("GET", path, "", "", 404)
	var count int64
	if err := db.Model(&models.Comment{}).Where("post_id = ?", post.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("comments not deleted: %d, %v", count, err)
	}
}
