package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"homework04/auth"
	"homework04/config"
	"homework04/models"
	"homework04/router"
)

func TestRegistrationAndLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := config.OpenDatabase(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}
	const secret = "test-secret"
	r := router.New(db, secret)
	request := func(path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w
	}
	w := request("/register", `{"username":"alice","email":"alice@example.com","password":"secret123"}`, 201)
	if strings.Contains(w.Body.String(), "secret123") || strings.Contains(w.Body.String(), "password") {
		t.Fatal("password exposed in response")
	}
	var user models.User
	if err := db.Where("username = ?", "alice").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("secret123")); err != nil {
		t.Fatal("password was not hashed correctly")
	}
	request("/register", `{"username":"alice","email":"other@example.com","password":"secret123"}`, 409)
	request("/register", `{"username":"other","email":"alice@example.com","password":"secret123"}`, 409)
	request("/register", `{"username":"x","email":"invalid","password":"secret123"}`, 400)
	request("/register", `{"username":"x","email":"x@example.com","password":"`+strings.Repeat("a", 73)+`"}`, 400)
	request("/login", `{"username":"alice","password":"wrong"}`, 401)
	request("/login", `{"username":"missing","password":"wrong"}`, 401)
	w = request("/login", `{"username":"alice","password":"secret123"}`, 200)
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	claims := &auth.Claims{}
	token, err := jwt.ParseWithClaims(response.Token, claims, func(token *jwt.Token) (interface{}, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.UserID != user.ID {
		t.Fatalf("invalid token or user ID: %v", err)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil || claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time) != 24*time.Hour {
		t.Fatal("unexpected token lifetime")
	}
	if strings.Contains(w.Body.String(), "password_hash") || strings.Contains(w.Body.String(), user.PasswordHash) {
		t.Fatal("password hash exposed")
	}
}
