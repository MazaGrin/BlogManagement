package mocks

import (
	"BlogManagement/internal/model"

	"github.com/stretchr/testify/mock"
)

type MockPostRepository struct {
	mock.Mock
}

func (m *MockPostRepository) Create(post model.Post) (*model.Post, error) {
	args := m.Called(post)
	var r0 *model.Post
	if args.Get(0) != nil {
		r0 = args.Get(0).(*model.Post)
	}
	return r0, args.Error(1)
}
func (m *MockPostRepository) GetById(id uint) (*model.Post, error) {
	args := m.Called(id)
	var post *model.Post
	if args.Get(0) != nil {
		post = args.Get(0).(*model.Post)
	}
	return post, args.Error(1)
}
func (m *MockPostRepository) Update(post model.Post) error {
	args := m.Called(post)
	return args.Error(0)
}
func (m *MockPostRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}
func (m *MockPostRepository) List() ([]model.Post, error) {
	args := m.Called()
	return args.Get(0).([]model.Post), args.Error(1)
}
func (m *MockPostRepository) GetAll(limit, offset int) ([]model.Post, error) {
	args := m.Called(limit, offset)
	return args.Get(0).([]model.Post), args.Error(1)
}
func (m *MockPostRepository) GetPostsToPublish() ([]model.Post, error) {
	args := m.Called()
	return args.Get(0).([]model.Post), args.Error(1)
}
func (m *MockPostRepository) GetCount() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}
