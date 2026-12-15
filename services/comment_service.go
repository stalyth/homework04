package services

import (
	"errors"

	"gorm.io/gorm"

	"homework04/models"
)

type CommentService struct{ DB *gorm.DB }

func requirePost(db *gorm.DB, postID uint) error {
	var post models.Post
	err := db.Select("id").First(&post, postID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrPostNotFound
	}
	return err
}

func (s CommentService) List(postID uint) ([]models.Comment, error) {
	comments := make([]models.Comment, 0)
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := requirePost(tx, postID); err != nil {
			return err
		}
		return tx.Where("post_id = ?", postID).Order("id ASC").Find(&comments).Error
	})
	return comments, err
}

func (s CommentService) Create(postID, userID uint, content string) (*models.Comment, error) {
	comment := &models.Comment{PostID: postID, UserID: userID, Content: content}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := requirePost(tx, postID); err != nil {
			return err
		}
		return tx.Create(comment).Error
	})
	if err != nil {
		return nil, err
	}
	return comment, nil
}
