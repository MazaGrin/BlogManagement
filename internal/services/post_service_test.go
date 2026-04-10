package services

import (
	"BlogManagement/internal/model"
	"BlogManagement/internal/storage/mocks"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreatePost(t *testing.T) {

	testUser := model.User{Id: 1, Username: "testuser", PasswordHash: "hashpass", Email: "testuser@example.com"}

	tests := []struct {
		name          string
		state         string
		publishAt     time.Time
		expectError   bool
		expectedState string
	}{
		{
			name:          "Draft when future publish_at",
			state:         "",
			publishAt:     time.Now().Add(1 * time.Hour),
			expectError:   false,
			expectedState: "DRAFT",
		},
		{
			name:          "Published when zero publish_at",
			state:         "",
			publishAt:     time.Time{},
			expectError:   false,
			expectedState: "PUBLISHED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPost := model.Post{
				Title:     tt.name,
				Content:   "Content",
				AuthorId:  testUser.Id,
				PublishAt: tt.publishAt,
				State:     tt.state,
			}
			mockPostRepo := new(mocks.MockPostRepository)
			postService := NewPostService(mockPostRepo)
			mockPostRepo.On("Create", mock.MatchedBy(func(p model.Post) bool {
				return p.Title == testPost.Title && p.Content == testPost.Content && p.State == tt.expectedState && p.AuthorId == testUser.Id
			})).Return(&model.Post{Id: 1, Title: testPost.Title, Content: testPost.Content, AuthorId: testUser.Id, State: tt.expectedState}, nil)

			testPost.State = ""
			created, err := postService.Create(testPost)
			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if created.State != tt.expectedState {
				t.Errorf("Expected state %s, got %s", tt.expectedState, created.State)
			}
			mockPostRepo.AssertExpectations(t)
		})
	}
}

func TestGetPostsToPublish(t *testing.T) {
	mockPostRepo := new(mocks.MockPostRepository)
	postService := NewPostService(mockPostRepo)

	fixedTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	posts := []model.Post{
		{
			Id:        1,
			Title:     "Test to publish",
			Content:   "Content",
			AuthorId:  1,
			PublishAt: fixedTime,
			State:     "DRAFT",
		},
	}

	mockPostRepo.On("GetPostsToPublish").Return(posts, nil)
	result, err := postService.GetPostsToPublish()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 1 {
		t.Errorf("expected 1 posts, got %d", len(result))
	}
	mockPostRepo.AssertExpectations(t)
}

func TestGetAllPagination(t *testing.T) {
	createdPosts := make([]model.Post, 5)
	for i := 0; i < 5; i++ {
		createdPosts[i] = model.Post{Title: fmt.Sprintf("Post %d", i+1), State: "PUBLISHED"}
	}

	cases := []struct {
		name          string
		page          int
		page_size     int
		expected      []model.Post
		expectedLen   int
		expectedFirst string
	}{
		{"First 2 posts", 1, 2, []model.Post{createdPosts[0], createdPosts[1]}, 2, "Post 1"},
		{"Next 2 posts", 2, 2, []model.Post{createdPosts[2], createdPosts[3]}, 2, "Post 3"},
		{"Next 3 posts", 2, 3, []model.Post{createdPosts[3], createdPosts[4]}, 2, "Post 4"},
		{"Offset beyond", 3, 10, []model.Post{}, 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockPostRepo := new(mocks.MockPostRepository)
			postService := NewPostService(mockPostRepo)

			mockPostRepo.On("GetAll", tc.page, tc.page_size).Return(tc.expected, nil)

			result, err := postService.GetWithPagination(tc.page, tc.page_size)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(result) != tc.expectedLen {
				t.Fatalf("expected %d results, got %d", tc.expectedLen, len(result))
			}
			if tc.expectedLen > 0 && result[0].Title != tc.expectedFirst {
				t.Errorf("expected first post title %q, got %q", tc.expectedFirst, result[0].Title)
			}

			mockPostRepo.AssertExpectations(t)
		})
	}
}

func TestPublishPost(t *testing.T) {
	mockPostRepo := new(mocks.MockPostRepository)
	postService := NewPostService(mockPostRepo)

	fixedTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	testPost := model.Post{Id: 1, State: "DRAFT", PublishAt: fixedTime}

	mockPostRepo.On("GetById", uint(1)).Return(&testPost, nil)

	mockPostRepo.On("Update", mock.MatchedBy(func(p model.Post) bool {
		return p.Id == uint(1) && p.State == "PUBLISHED" && !p.UpdatedAt.IsZero()
	})).Return(nil)

	err := postService.PublishPost(uint(1))

	assert.NoError(t, err)

	mockPostRepo.AssertExpectations(t)
}
