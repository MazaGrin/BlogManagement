package model

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type UpdateUserRequest struct {
	Username *string `json:"username,omitempty" binding:"omitempty,min=3"`
	Email    *string `json:"email,omitempty" binding:"omitempty,email"`
	Password *string `json:"password,omitempty" binding:"omitempty,min=6"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}
type GetPostRequest struct {
	PostID uint `json:"post_id" binding:"required"`
}

type GetPostsRequest struct {
	PageSize int `json:"page_size" binding:"required,min=1,max=100"`
	Page     int `json:"page" binding:"required,min=1"`
}

type CreatePostRequest struct {
	Title     string     `json:"title" binding:"required"`
	Content   string     `json:"content"`
	State     string     `json:"state,omitempty"`
	PublishAt *time.Time `json:"publish_at,omitempty"`
}

type UpdatePostRequest struct {
	ID      uint    `json:"id" binding:"required"`
	Title   *string `json:"title,omitempty" binding:"omitempty"`
	Content *string `json:"content,omitempty"`
	State   *string `json:"state,omitempty"`
}

type PostResponse struct {
	ID        uint         `json:"id"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	State     string       `json:"state"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	PublishAt time.Time    `json:"publish_at"`
	Author    UserResponse `json:"author,omitempty"`
}

// CreateCommentRequest — запрос на создание комментария
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
	PostID  uint   `json:"post_id" binding:"required"`
}

// UpdateCommentRequest — запрос на обновление комментария
type UpdateCommentRequest struct {
	Content *string `json:"content,omitempty" binding:"omitempty"`
	PostID  uint    `json:"post_id" binding:"required"`
}

// CommentResponse — ответ с данными комментария (включает автора)
type CommentResponse struct {
	ID        uint         `json:"id"`
	PostID    uint         `json:"post_id"`
	Content   string       `json:"content"`
	CreatedAt time.Time    `json:"created_at"`
	Author    UserResponse `json:"author,omitempty"`
}
type PostCommentsResponse struct {
	Comments []CommentResponse `json:"comments"`
}

type PaginatedPostsResponse struct {
	Posts []PostResponse `json:"posts"`
}
