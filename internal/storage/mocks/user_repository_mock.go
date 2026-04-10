package mocks

import (
	"BlogManagement/internal/model"

	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(username, passwordHash, email string) (*model.User, error) {
	args := m.Called(username, passwordHash, email)
	var user *model.User
	if args.Get(0) != nil {
		user = args.Get(0).(*model.User)
	}
	return user, args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*model.User, error) {
	args := m.Called(email)
	var user *model.User
	if args.Get(0) != nil {
		user = args.Get(0).(*model.User)
	}

	return user, args.Error(1)
}
func (m *MockUserRepository) GetById(id uint) (*model.User, error) {
	args := m.Called(id)
	var user *model.User
	if args.Get(0) != nil {
		user = args.Get(0).(*model.User)
	}
	return user, args.Error(1)
}
func (m *MockUserRepository) GetByUsername(username string) (*model.User, error) {
	args := m.Called(username)
	var user *model.User
	if args.Get(0) != nil {
		user = args.Get(0).(*model.User)
	}
	return user, args.Error(1)
}
func (m *MockUserRepository) Update(user model.User) error {
	args := m.Called(user)
	return args.Error(0)
}
func (m *MockUserRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)

}
func (m *MockUserRepository) List() ([]model.User, error) {
	args := m.Called()
	return args.Get(0).([]model.User), args.Error(1)

}
