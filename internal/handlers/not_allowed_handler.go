package handlers

import (
	"net/http"
)

type NotAllowedHandler struct {
}

func NewNotAllowedHandler() *NotAllowedHandler {
	return &NotAllowedHandler{}
}

func (h *NotAllowedHandler) MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	sendErrorResponse(w, "method is not supported", 405)
}
