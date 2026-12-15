package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"homework04/auth"
	"homework04/middleware"
)

func TestAuthRequired(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"
	valid, err := auth.GenerateToken(42, secret)
	if err != nil {
		t.Fatal(err)
	}
	sign := func(userID uint, expires *jwt.NumericDate, key string, method jwt.SigningMethod) string {
		t.Helper()
		claims := auth.Claims{UserID: userID, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: expires}}
		token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(key))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	past := jwt.NewNumericDate(time.Now().Add(-time.Hour))
	tests := []struct {
		name, header string
		want         int
	}{
		{"valid", "Bearer " + valid, http.StatusOK},
		{"case insensitive scheme", "bearer " + valid, http.StatusOK},
		{"missing", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic " + valid, http.StatusUnauthorized},
		{"missing token", "Bearer", http.StatusUnauthorized},
		{"extra field", "Bearer " + valid + " extra", http.StatusUnauthorized},
		{"malformed", "Bearer invalid", http.StatusUnauthorized},
		{"wrong signature", "Bearer " + sign(42, future, "wrong-secret", jwt.SigningMethodHS256), http.StatusUnauthorized},
		{"wrong algorithm", "Bearer " + sign(42, future, secret, jwt.SigningMethodHS384), http.StatusUnauthorized},
		{"expired", "Bearer " + sign(42, past, secret, jwt.SigningMethodHS256), http.StatusUnauthorized},
		{"missing expiration", "Bearer " + sign(42, nil, secret, jwt.SigningMethodHS256), http.StatusUnauthorized},
		{"missing user id", "Bearer " + sign(0, future, secret, jwt.SigningMethodHS256), http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			r := gin.New()
			r.GET("/protected", middleware.AuthRequired(secret), func(c *gin.Context) {
				called = true
				id, ok := c.Get(middleware.UserIDKey)
				if !ok || id != uint(42) {
					t.Errorf("incorrect user ID: %v", id)
				}
				c.JSON(http.StatusOK, gin.H{"user_id": id})
			})
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
			if called != (tc.want == http.StatusOK) {
				t.Fatalf("handler called = %v", called)
			}
			if tc.want == http.StatusUnauthorized {
				var body map[string]any
				if json.Unmarshal(w.Body.Bytes(), &body) != nil || body["error"] == nil {
					t.Fatal("missing JSON error")
				}
			}
		})
	}
}
