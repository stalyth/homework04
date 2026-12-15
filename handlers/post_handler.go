package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"homework04/middleware"
	"homework04/services"
)

type PostHandler struct{ Posts services.ArticleService }

type postRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func postID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil || id == 0 || uint64(uint(id)) != id {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post id"})
		return 0, false
	}
	return uint(id), true
}

func bindPost(c *gin.Context) (postRequest, bool) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and content are required"})
		return req, false
	}
	return req, true
}

func postError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrPostNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
	case errors.Is(err, services.ErrPostForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "not the post author"})
	default:
		log.Printf("post operation: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func currentUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get(middleware.UserIDKey)
	id, ok := value.(uint)
	if !exists || !ok || id == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing token"})
		return 0, false
	}
	return id, true
}

func (h PostHandler) List(c *gin.Context) {
	posts, err := h.Posts.List()
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

func (h PostHandler) Get(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	post, err := h.Posts.Get(id)
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"post": post})
}

func (h PostHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req, ok := bindPost(c)
	if !ok {
		return
	}
	post, err := h.Posts.Create(userID, req.Title, req.Content)
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"post": post})
}

func (h PostHandler) Update(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req, ok := bindPost(c)
	if !ok {
		return
	}
	post, err := h.Posts.Update(id, userID, req.Title, req.Content)
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"post": post})
}

func (h PostHandler) Delete(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if err := h.Posts.Delete(id, userID); err != nil {
		postError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
