package services

import (
	"BlogManagement/internal/model"
	"BlogManagement/internal/storage"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo  storage.UserRepository
	jwtSecret []byte
}

func NewUserService(userRepo storage.UserRepository) *UserService {

	envPath := filepath.Join("..", "..", ".env")
	if err := godotenv.Load(envPath); err != nil {
		log.Println("⚠️  .env file not found, using system env")
	}

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be at least 32 characters long")
	}
	return &UserService{userRepo: userRepo, jwtSecret: jwtSecret}
}

func (s *UserService) Register(username, password, email string) (*model.User, error) {
	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("Error hashing password: %v", err)
	}
	createdUser, err := s.userRepo.Create(username, hashedPassword, email)
	if err != nil {
		return nil, err
	}
	return createdUser, nil
}

func (s *UserService) Login(email, password string) (*model.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	if !CheckPassword(password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}
	return user, nil
}
func (s *UserService) GetUserById(id uint) (*model.User, error) {
	user, err := s.userRepo.GetById(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
func (s *UserService) ValidateToken(tokenString string) (*model.Claims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("Token is empty")
	}
	claims := &model.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
			}
			return s.jwtSecret, nil
		})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	now := time.Now()
	if claims.ExpiresAt != nil && now.After(claims.ExpiresAt.Time) {

		return nil, fmt.Errorf("token has expired")
	}
	if claims.NotBefore != nil && now.Before(claims.NotBefore.Time) {
		return nil, fmt.Errorf("token not yet valid")
	}
	return claims, nil
}

func (s *UserService) UserExistsByEmail(email string) (bool, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return false, fmt.Errorf("Error checking if user exists: %v", err)
	}
	return user != nil, nil
}

func (s *UserService) ListUsers() ([]model.User, error) {
	users, err := s.userRepo.List()
	if err != nil {
		return nil, fmt.Errorf("Error listing users: %v", err)
	}
	return users, nil
}

func (s *UserService) Delete(id uint) error {
	// Проверяем, существует ли пользователь
	user, err := s.userRepo.GetById(id)
	if err != nil {
		return fmt.Errorf("error checking user existence: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}

	// Удаляем пользователя
	err = s.userRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("error deleting user: %w", err)
	}

	return nil
}

// HashPassword хеширует пароль с использованием bcrypt
func (s *UserService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword проверяет пароль против хеша
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken создает JWT токен для пользователя
func (s *UserService) GenerateToken(user model.User) (string, error) {
	claims := &model.Claims{
		UserId:   user.Id,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	return tokenString, nil
}

// ValidatePassword проверяет требования к паролю
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	hasUpper := false
	hasDigit := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}
	return nil
}

// ValidateEmail проверяет формат email (базовая проверка)
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("email is incorrect")
	}
	return nil
}
