package services

import (
	"BlogManagement/internal/model"
	"BlogManagement/internal/storage/mocks"
	"testing"

	"github.com/stretchr/testify/mock"
)

func TestUserService_Register(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	userService := NewUserService(mockUserRepo)

	testPassword := "testpassword123"
	testUser := model.User{Username: "testuser", Email: "testuser@example.com"}

	mockUserRepo.On("Create", testUser.Username, mock.Anything, testUser.Email).Return(&testUser, nil)

	user, err := userService.Register("testuser", testPassword, "testuser@example.com")

	if err != nil {
		t.Fatalf("error while registering user: %s", err)
	}
	if user == nil {
		t.Fatalf("expected user, got nil")
	}
}

func TestUserService_GetById(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	userService := NewUserService(mockUserRepo)

	testUser := model.User{Id: 1, Username: "testuser", Email: "testuser@example.com"}

	mockUserRepo.On("GetById", testUser.Id).Return(&testUser, nil)

	user, err := userService.GetUserById(testUser.Id)
	if err != nil {
		t.Fatalf("error while getting user by id: %s", err)
	}
	if user == nil {
		t.Fatalf("expected user, got nil")
	}
	if user.Id != testUser.Id {
		t.Errorf("expected user id %d, got %d", testUser.Id, user.Id)
	}
}

func TestUserService_Login(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	userService := NewUserService(mockUserRepo)

	testPassword := "testpassword123"
	testPasswordHash, err := userService.HashPassword(testPassword)
	if err != nil {
		t.Fatalf("error while hashing password: %s", err)
	}
	testUser := model.User{Id: 1, Username: "testuser", Email: "testuser@example.com", PasswordHash: testPasswordHash}

	mockUserRepo.On("GetByEmail", testUser.Email).Return(&testUser, nil)
	user, err := userService.Login("testuser@example.com", testPassword)
	if err != nil {
		t.Fatalf("error while logging in: %s", err)
	}
	if user == nil {
		t.Fatalf("expected user, got nil")
	}
	if user.Id != testUser.Id {
		t.Errorf("expected user id %d, got %d", testUser.Id, user.Id)
	}
}

func TestUserService_ListUsers(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	userService := NewUserService(mockUserRepo)

	testUsers := []model.User{
		{Id: 1, Username: "testuser1", Email: "usera@example.com", PasswordHash: "testPasswordHash1"},
		{Id: 2, Username: "testuser2", Email: "userb@example.com", PasswordHash: "testPasswordHash2"},
	}

	mockUserRepo.On("List").Return(testUsers, nil)

	users, err := userService.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers error: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestUserService_HashPassword(t *testing.T) {

	mockUserRepo := new(mocks.MockUserRepository)
	userService := NewUserService(mockUserRepo)

	password := "testpassword123"

	hashed, err := userService.HashPassword(password)
	if err != nil {
		t.Errorf("Unexpected error hashing password: %v", err)
	}

	if hashed == password {
		t.Errorf("Hashed password should not equal plain password")
	}

	if !CheckPassword(password, hashed) {
		t.Errorf("CheckPassword should return true for correct password")
	}

	if CheckPassword("wrongpassword", hashed) {
		t.Errorf("CheckPassword should return false for incorrect password")
	}
}
