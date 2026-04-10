package handlers

import (
	"BlogManagement/internal/middleware"
	"BlogManagement/internal/model"
	"BlogManagement/internal/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type PostHandler struct {
	postService *services.PostService
	userService *services.UserService
}

func NewPostHandler(postService *services.PostService, userService *services.UserService) *PostHandler {
	return &PostHandler{postService: postService, userService: userService}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePostRequest
	if err := parseJSONRequest(r, &req); err != nil {
		sendErrorResponse(w, "JSON is incorrect: "+err.Error(), http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		sendErrorResponse(w, "user id not found in context", http.StatusUnauthorized)
		return
	}

	user, err := h.userService.GetUserById(userID)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("User id not found in DB %d: %v", userID, err), http.StatusNotFound)
		return
	}
	if req.PublishAt != nil && req.PublishAt.Before(time.Now()) {
		sendErrorResponse(w, "cannot publish post with past publish date", http.StatusBadRequest)
	}
	post := model.Post{
		Title:     req.Title,
		Content:   req.Content,
		AuthorId:  userID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		PublishAt: time.Now(),
		State:     req.State,
	}
	if req.PublishAt != nil {
		post.PublishAt = *req.PublishAt
	}

	createdPost, err := h.postService.Create(post)
	if err != nil {
		sendErrorResponse(w, "error creating post: "+err.Error(), http.StatusInternalServerError)
		return
	}

	author := model.UserResponse{
		ID:       user.Id,
		Username: user.Username,
		Email:    user.Email,
	}

	response := model.PostResponse{
		ID:        createdPost.Id,
		Title:     createdPost.Title,
		Content:   createdPost.Content,
		State:     createdPost.State,
		CreatedAt: createdPost.CreatedAt,
		UpdatedAt: createdPost.UpdatedAt,
		PublishAt: createdPost.PublishAt,
		Author:    author,
	}

	sendJSONResponse(w, response, http.StatusCreated)
}

func (h *PostHandler) GetById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postIdStr := vars["post_id"]
	postId, err := strconv.ParseUint(postIdStr, 10, 32)
	if err != nil {
		sendErrorResponse(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	postID := uint(postId)

	post, err := h.postService.GetById(postID)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("error getting post with id %d: %v", postID, err), http.StatusInternalServerError)
		return
	}

	if post == nil {
		sendErrorResponse(w, fmt.Sprintf(" post with id %d not found", postID), http.StatusNotFound)
		return
	}
	user, err := h.userService.GetUserById(post.AuthorId)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("User id not found in DB %d: %v", post.AuthorId, err), http.StatusInternalServerError)
		return
	}

	author := model.UserResponse{
		ID:       user.Id,
		Username: user.Username,
		Email:    user.Email,
	}
	response := model.PostResponse{
		ID:        post.Id,
		Title:     post.Title,
		Content:   post.Content,
		State:     post.State,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
		PublishAt: post.PublishAt,
		Author:    author,
	}

	sendJSONResponse(w, response, http.StatusOK)
}

func (h *PostHandler) GetAllPaginated(w http.ResponseWriter, r *http.Request) {

	pageSizeStr := r.URL.Query().Get("page_size")
	pageSize := 10
	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil || pageSize <= 0 {
			sendErrorResponse(w, "Invalid page size parameter", http.StatusBadRequest)
			return
		}
	}

	pageStr := r.URL.Query().Get("page")
	page := 0
	if pageStr != "" {
		var err error
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 0 {
			sendErrorResponse(w, "Invalid page parameter", http.StatusBadRequest)
			return
		}
	}

	// Получаем посты и общее количество
	posts, err := h.postService.GetWithPagination(page, pageSize)
	if err != nil {
		sendErrorResponse(w, "Error retrieving posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Формируем ответы с информацией об авторах
	var responses []model.PostResponse
	for _, post := range posts {
		user, err := h.userService.GetUserById(post.AuthorId)
		if err != nil {
			sendErrorResponse(w, fmt.Sprintf("Error retrieving author for post %d: %v", post.Id, err), http.StatusInternalServerError)
			return
		}

		author := model.UserResponse{
			ID:       user.Id,
			Username: user.Username,
			Email:    user.Email,
		}

		response := model.PostResponse{
			ID:        post.Id,
			Title:     post.Title,
			Content:   post.Content,
			State:     post.State,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
			PublishAt: post.PublishAt,
			Author:    author,
		}

		responses = append(responses, response)
	}

	paginatedResponse := model.PaginatedPostsResponse{
		Posts: responses,
	}

	sendJSONResponse(w, paginatedResponse, http.StatusOK)
}

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postIdStr := vars["post_id"]
	postId, err := strconv.ParseUint(postIdStr, 10, 32)
	if err != nil {
		sendErrorResponse(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	postID := uint(postId)
	var req model.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetById(postID)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("error getting post with id %d: %v", postID, err), http.StatusInternalServerError)
		return
	}
	if post == nil {
		sendErrorResponse(w, fmt.Sprintf(" post with id %d not found", postID), http.StatusNotFound)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		http.Error(w, "User id not found in context", http.StatusNotFound)
		return
	}

	if userID != post.AuthorId {
		sendErrorResponse(w, fmt.Sprintf("user has no rights to update the post"), http.StatusForbidden)
		return
	}
	if req.Title != nil {
		post.Title = *req.Title
	}
	if req.Content != nil {
		post.Content = *req.Content
	}
	if req.State != nil {
		post.State = *req.State
	}

	err = h.postService.Update(*post)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("error updating post with id %d: %v", postID, err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postIdStr := vars["post_id"]
	postId, err := strconv.ParseUint(postIdStr, 10, 32)
	if err != nil {
		sendErrorResponse(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetById(uint(postId))
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("error checking post with id %d: %v", postId, err), http.StatusInternalServerError)
		return
	}
	if post == nil {
		sendErrorResponse(w, fmt.Sprintf(" post with id %d not found", postId), http.StatusNotFound)
		return
	}
	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		http.Error(w, "User id not found in context", http.StatusNotFound)
		return
	}

	if userID != post.AuthorId {
		sendErrorResponse(w, fmt.Sprintf("user has no rights to delete the post"), http.StatusForbidden)
		return
	}
	err = h.postService.Delete(uint(postId))
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("error deleting post ID with id %d: %v", uint(postId), err), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
