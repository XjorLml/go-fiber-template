package domain

import (
	"time"
)

// ─── Entity ────────────────────────────────────────────────────────────────────

type User struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // never serialized
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── DTOs ──────────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateUserRequest struct {
	Name  string `json:"name"  validate:"omitempty,min=2,max=100"`
	Email string `json:"email" validate:"omitempty,email"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// ─── Repository Port ───────────────────────────────────────────────────────────

type UserRepository interface {
	FindAll(page, limit int) ([]User, int64, error)
	FindByID(id uint) (*User, error)
	FindByEmail(email string) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id uint) error
}

// ─── Service Port ──────────────────────────────────────────────────────────────

type UserService interface {
	GetAll(page, limit int) ([]User, int64, error)
	GetByID(id uint) (*User, error)
	Register(req *RegisterRequest) (*User, error)
	Login(req *LoginRequest) (*AuthResponse, error)
	Update(id uint, req *UpdateUserRequest) (*User, error)
	Delete(id uint) error
}
