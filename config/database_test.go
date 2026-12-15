package config_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"homework04/config"
	"homework04/models"
)

func TestModelsAndDatabaseConstraints(t *testing.T) {
	db, err := config.OpenDatabase(filepath.Join(t.TempDir(), "test.db"))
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

	user := models.User{Username: "alice", PasswordHash: "hashed-password", Email: "alice@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(user)
	if err != nil || strings.Contains(string(encoded), user.PasswordHash) {
		t.Fatalf("password hash exposed or JSON encoding failed: %s, %v", encoded, err)
	}
	if err := db.Create(&models.User{Username: user.Username, PasswordHash: "hash", Email: "other@example.com"}).Error; err == nil {
		t.Fatal("duplicate username accepted")
	}
	if err := db.Create(&models.Post{Title: "orphan", Content: "body", UserID: user.ID + 100}).Error; err == nil {
		t.Fatal("post with nonexistent author accepted")
	}
	post := models.Post{Title: "title", Content: "body", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}
	comment := models.Comment{Content: "comment", UserID: user.ID, PostID: post.ID}
	if err := db.Create(&comment).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&post).Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&models.Comment{}).Where("id = ?", comment.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("comment was not deleted with post: count=%d err=%v", count, err)
	}
}
