// Package router configures the application's HTTP routes and middleware.
package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework04/handlers"
	"homework04/middleware"
	"homework04/services"
)

// New creates the HTTP engine and registers the application's routes.
func New(db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Logger(gin.DefaultWriter), gin.Recovery())
	users := handlers.UserHandler{Users: services.UserService{DB: db}, JWTSecret: jwtSecret}
	r.POST("/register", users.Register)
	r.POST("/login", users.Login)
	articles := handlers.PostHandler{Posts: services.ArticleService{DB: db}}
	comments := handlers.CommentHandler{Comments: services.CommentService{DB: db}}
	r.GET("/article", articles.List)
	r.GET("/article/:id", articles.Get)
	r.GET("/article/:id/comments", comments.List)

	// Register authenticated routes on this group.
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired(jwtSecret))
	protected.POST("/article", articles.Create)
	protected.POST("/article/:id/comments", comments.Create)
	protected.PUT("/article/:id", articles.Update)
	protected.DELETE("/article/:id", articles.Delete)
	return r
}
