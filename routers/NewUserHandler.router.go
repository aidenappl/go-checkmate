package routers

import (
	"encoding/json"
	"net/http"

	"github.com/aidenappl/go-checkmate/handlers"
	"github.com/aidenappl/go-checkmate/responder"
	"github.com/aidenappl/go-checkmate/structs"
)

type NewUserHandlerRequest struct {
	Name     string           `json:"name"`
	Email    string           `json:"email"`
	Password string           `json:"password"`
	Role     structs.UserRole `json:"role"`
}

func NewUserHandler(w http.ResponseWriter, r *http.Request) {
	var req NewUserHandlerRequest

	// Check if body has been parsed correctly
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder.ParsingError(w, err)
		return
	}

	// Validate fields
	if req.Name == "" {
		responder.ParamError(w, "name")
		return
	}
	if req.Email == "" {
		responder.ParamError(w, "email")
		return
	}
	if req.Password == "" {
		responder.ParamError(w, "password")
		return
	}

	// Set default role if empty
	if req.Role == "" {
		req.Role = structs.UserRoleMember
	}

	// Send to create user
	user, err := handlers.CreateUser(structs.User{
		Email:    req.Email,
		Name:     &req.Name,
		Role:     req.Role,
		Password: req.Password,
	})
	if err != nil {
		responder.SendError(w, http.StatusInternalServerError, "failed to create user", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	responder.New(w, user)
}
