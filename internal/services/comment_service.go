package services

import (
	"BlogManagement/internal/model"
	"BlogManagement/internal/storage"
)
type CommentService struct {
	commentRepo storage.CommentRepository
}

func NewCommentService(commentRepo storage.CommentRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo}
}	

func (s *CommentService) Create(comment model.Comment) error {
	return s.commentRepo.Create(comment)
}

func (s *CommentService) GetByPostId(postId uint) (*[]model.Comment, error) {
	return s.commentRepo.GetByPostId(postId)
}

func (s *CommentService) GetById(id uint) (*model.Comment, error) {
	return s.commentRepo.GetById(id)
}

func (s *CommentService) Update(comment model.Comment) error {
	return s.commentRepo.Update(comment)
}

func (s *CommentService) Delete(id uint) error {
	return s.commentRepo.Delete(id)
}

