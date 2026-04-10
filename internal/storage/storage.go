package storage

import "BlogManagement/internal/model"

type UserRepository interface {
	Create(username, passwordHash, email string) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	GetById(id uint) (*model.User, error)
	Update(user model.User) error
	Delete(id uint) error
	List() ([]model.User, error)
}

type PostRepository interface {
	Create(post model.Post) (*model.Post, error)
	GetById(id uint) (*model.Post, error)
	Update(post model.Post) error
	Delete(id uint) error
	List() ([]model.Post, error)
	GetAll(limit, offset int) ([]model.Post, error)
	GetPostsToPublish() ([]model.Post, error)
	GetCount() (int, error)
}

type CommentRepository interface {
	Create(comment model.Comment) error
	GetByPostId(postId uint) (*[]model.Comment, error)
	GetById(id uint) (*model.Comment, error)
	Update(comment model.Comment) error
	Delete(id uint) error
}
