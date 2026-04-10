package model

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	Id           uint
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}
type Post struct {
	Id        uint
	Title     string
	Content   string
	AuthorId  uint
	CreatedAt time.Time
	UpdatedAt time.Time
	PublishAt time.Time
	State     string
}

type Comment struct {
	Id        uint
	PostId    uint
	Content   string
	AuthorId  uint
	CreatedAt time.Time
}

// Claims структура для JWT токена
type Claims struct {
	UserId   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
