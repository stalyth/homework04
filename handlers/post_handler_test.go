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

func TestPostRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := config.OpenDatabase(filepath.Join(t.TempDir(), "posts.db"))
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
	alice := models.User{Username: "alice", Email: "alice@example.com", PasswordHash: "hash"}
	bob := models.User{Username: "bob", Email: "bob@example.com", PasswordHash: "hash"}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}
	const secret = "test-secret"
	aliceToken, err := auth.GenerateToken(alice.ID, secret)
	if err != nil {
		t.Fatal(err)
	}
	bobToken, err := auth.GenerateToken(bob.ID, secret)
	if err != nil {
		t.Fatal(err)
	}
	r := router.New(db, secret)
	request := func(method, path, body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d, body %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	w := request(http.MethodGet, "/article", "", "", 200)
	if w.Body.String() != "{\"posts\":[]}" {
		t.Fatalf("empty list: %s", w.Body.String())
	}
	request("POST", "/article", `{"title":"one","content":"body"}`, "", 401)
	request("POST", "/article", `{"title":"one","content":"body"}`, "invalid", 401)
	request("POST", "/article", `{"title":" ","content":"body"}`, aliceToken, 400)
	request("POST", "/article", `{"title":"one"}`, aliceToken, 400)
	w = request("POST", "/article", fmt.Sprintf(`{"title":"one","content":"body","user_id":%d}`, bob.ID), aliceToken, 201)
	var created struct {
		Post models.Post `json:"post"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Post.ID == 0 || created.Post.UserID != alice.ID {
		t.Fatalf("incorrect author: %+v", created.Post)
	}
	path := fmt.Sprintf("/article/%d", created.Post.ID)
	w = request("GET", path, "", "", 200)
	var detail struct {
		Post models.Post `json:"post"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil || detail.Post.Title != "one" {
		t.Fatalf("detail: %s, %v", w.Body.String(), err)
	}
	w = request("GET", "/article", "", "", 200)
	var list struct {
		Posts []models.Post `json:"posts"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Posts) != 1 || list.Posts[0].ID != created.Post.ID {
		t.Fatalf("list: %s, %v", w.Body.String(), err)
	}
	request("GET", "/article/invalid", "", "", 400)
	request("GET", "/article/99999", "", "", 404)
	request("PUT", path, `{"title":"other","content":"changed"}`, bobToken, 403)
	request("DELETE", path, "", bobToken, 403)
	request("PUT", path, `{"title":"only"}`, aliceToken, 400)
	request("PUT", "/article/99999", `{"title":"a","content":"b"}`, aliceToken, 404)
	request("DELETE", "/article/99999", "", aliceToken, 404)
	w = request("PUT", path, `{"title":"updated","content":"new body"}`, aliceToken, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil || detail.Post.Title != "updated" || detail.Post.Content != "new body" {
		t.Fatalf("update: %s, %v", w.Body.String(), err)
	}
	comment := models.Comment{UserID: bob.ID, PostID: created.Post.ID, Content: "comment"}
	if err := db.Create(&comment).Error; err != nil {
		t.Fatal(err)
	}
	request("DELETE", path, "", "", 401)
	request("DELETE", path, "", aliceToken, 204)
	request("GET", path, "", "", 404)
	var count int64
	if err := db.Model(&models.Comment{}).Where("id = ?", comment.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("comment not deleted: %d, %v", count, err)
	}
}
