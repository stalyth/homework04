package services

import (
	"errors"

	"gorm.io/gorm"

	"homework04/models"
)

var (
	ErrPostNotFound  = errors.New("post not found")
	ErrPostForbidden = errors.New("not the post author")
)

type ArticleService struct{ DB *gorm.DB }

func (s ArticleService) List() ([]models.Post, error) {
	posts := make([]models.Post, 0)
	err := s.DB.Order("id DESC").Find(&posts).Error
	return posts, err
}

func (s ArticleService) Get(id uint) (*models.Post, error) {
	var post models.Post
	err := s.DB.First(&post, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPostNotFound
	}
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (s ArticleService) Create(userID uint, title, content string) (*models.Post, error) {
	post := &models.Post{UserID: userID, Title: title, Content: content}
	if err := s.DB.Create(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

// missingOrForbidden distinguishes a missing post from one owned by another user.
func (s ArticleService) missingOrForbidden(id uint) error {
	_, err := s.Get(id)
	if err != nil {
		return err
	}
	return ErrPostForbidden
}

func (s ArticleService) Update(id, userID uint, title, content string) (*models.Post, error) {
	result := s.DB.Model(&models.Post{}).Where("id = ? AND user_id = ?", id, userID).Updates(map[string]interface{}{"title": title, "content": content})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, s.missingOrForbidden(id)
	}
	return s.Get(id)
}

func (s ArticleService) Delete(id, userID uint) error {
	result := s.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Post{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return s.missingOrForbidden(id)
	}
	return nil
}
