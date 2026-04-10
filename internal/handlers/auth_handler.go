package handlers

import (
	"BlogManagement/internal/middleware"
	"BlogManagement/internal/model"
	"BlogManagement/internal/services"
	"fmt"
	"net/http"
	"regexp"
)

type AuthHandler struct {
	userService *services.UserService
}

func NewAuthHandler(userService *services.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

func (h *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req model.CreateUserRequest
	if err := parseJSONRequest(r, &req); err != nil {
		sendErrorResponse(w, "JSON is incorrect: "+err.Error(), 400)
		return
	}
	if err := validateRegisterRequest(&req); err != nil {
		sendErrorResponse(w, "Request is incorrect: "+err.Error(), 400)
		return
	}

	userExists, err := h.userService.UserExistsByEmail(req.Email)
	if err != nil {
		sendErrorResponse(w, "error during request: "+err.Error(), 500)
		return
	}
	if userExists {
		sendErrorResponse(w, "user with this email already exists", 409)
		return
	}

	createdUser, err := h.userService.Register(req.Username, req.Password, req.Email)
	if err != nil {
		sendErrorResponse(w, "error creating user: "+err.Error(), 500)
		return
	}
	token, err := h.userService.GenerateToken(*createdUser)
	if err != nil {
		sendErrorResponse(w, "error generating token: "+err.Error(), 500)
		return
	}
	sendJSONResponse(w, model.AuthResponse{Token: token, User: *createdUser}, 200)
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req model.LoginRequest
	if err := parseJSONRequest(r, &req); err != nil {
		sendErrorResponse(w, "Invalid request payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	user, err := h.userService.Login(req.Email, req.Password)
	if err != nil {
		sendErrorResponse(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	token, err := h.userService.GenerateToken(*user)
	if err != nil {
		sendErrorResponse(w, "Error generating token: "+err.Error(), http.StatusInternalServerError)
		return
	}
	sendJSONResponse(w, model.AuthResponse{Token: token, User: *user}, http.StatusOK)
}

func (h *AuthHandler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		sendErrorResponse(w, "User not authenticated", http.StatusUnauthorized)
		return
	}
	user, err := h.userService.GetUserById(userID)
	if err != nil {
		sendErrorResponse(w, fmt.Sprintf("User with id %d not found: %v", userID, err), http.StatusNotFound)
		return
	}
	var resp model.UserResponse = model.UserResponse{ID: user.Id, Username: user.Username, Email: user.Email}
	sendJSONResponse(w, resp, http.StatusOK)
}

// validateRegisterRequest валидирует данные регистрации
func validateRegisterRequest(req *model.CreateUserRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.Username == "" {
		return fmt.Errorf("username is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}
	if len(req.Username) < 3 {
		return fmt.Errorf("username must be at least 3 characters long")

	}

	strictRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)

	// Проверяем соответствие регулярному выражению
	if !strictRegex.MatchString(req.Username) {
		return fmt.Errorf("username must contain only letters and digits")
	}
	return nil
}
