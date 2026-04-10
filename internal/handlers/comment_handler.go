package handlers

import (
	"BlogManagement/internal/middleware"
	"BlogManagement/internal/model"
	"BlogManagement/internal/services"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CommentHandler struct {
	commentService *services.CommentService
	postService    *services.PostService
	userService    *services.UserService
}

func NewCommentHandler(commentService *services.CommentService, postService *services.PostService, userService *services.UserService) *CommentHandler {
	return &CommentHandler{commentService: commentService, postService: postService, userService: userService}
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postIdStr := vars["post_id"]
	postId, err := strconv.ParseUint(postIdStr, 10, 32)
	if err != nil {
		sendErrorResponse(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	var req model.CreateCommentRequest
	if err := parseJSONRequest(r, &req); err != nil {
		sendErrorResponse(w, "JSON is incorrect: "+err.Error(), http.StatusBadRequest)
		return
	}
	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		sendErrorResponse(w, "user id not found in context", http.StatusUnauthorized)
		return
	}

	comment := model.Comment{
		Content:  req.Content,
		AuthorId: userID,
		PostId:   uint(postId),
	}

	err = h.commentService.Create(comment)
	if err != nil {
		sendErrorResponse(w, "failed to create comment: "+err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSONResponse(w, map[string]string{"message": "comment created successfully"}, http.StatusCreated)
}

func (h *CommentHandler) GetByPostId(w http.ResponseWriter, r *http.Request) {
	// Реализовать получение комментариев по ID поста

	vars := mux.Vars(r)
	postIdStr := vars["post_id"]
	postId, err := strconv.ParseUint(postIdStr, 10, 32)
	if err != nil {
		sendErrorResponse(w, "invalid post ID", http.StatusBadRequest)
		return
	}
	comments, err := h.commentService.GetByPostId(uint(postId))
	if err != nil {
		sendErrorResponse(w, "failed to retrieve comments", http.StatusInternalServerError)
		return
	}

	response := model.PostCommentsResponse{Comments: []model.CommentResponse{}}
	for _, comment := range *comments {
		commentResponse := model.CommentResponse{
			ID:        comment.Id,
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt,
			PostID:    uint(postId),
		}
		commentAuthor, err := h.userService.GetUserById(comment.AuthorId)
		if err != nil {
			sendErrorResponse(w, fmt.Sprintf("User id not found in DB %d: %v", comment.AuthorId, err), http.StatusInternalServerError)
			return
		}

		commentAuthorResponse := model.UserResponse{
			ID:       commentAuthor.Id,
			Username: commentAuthor.Username,
			Email:    commentAuthor.Email,
		}
		commentResponse.Author = commentAuthorResponse
		response.Comments = append(response.Comments, commentResponse)
	}
	sendJSONResponse(w, response, http.StatusCreated)
}

func (h *CommentHandler) GetById(w http.ResponseWriter, r *http.Request) {
	// Реализовать получение комментария по ID
}

func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Реализовать обновление комментария
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Реализовать удаление комментария
}
