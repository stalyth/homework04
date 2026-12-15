package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"homework04/services"
)

type CommentHandler struct{ Comments services.CommentService }

func (h CommentHandler) List(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	comments, err := h.Comments.List(id)
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"comments": comments})
}

func (h CommentHandler) Create(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content is required"})
		return
	}
	comment, err := h.Comments.Create(id, userID, req.Content)
	if err != nil {
		postError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"comment": comment})
}
