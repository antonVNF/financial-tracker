package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Transaction struct {
	ID          int64     `json:"id" db:"id"`
	Amount      float64   `json:"amount" db:"amount" validate:"required,gt=0"`
	Type        string    `json:"type" db:"type" validate:"required,oneof=income expense"`
	Category    string    `json:"category" db:"category" validate:"required"`
	Description string    `json:"description" db:"description"`
	Date        time.Time `json:"date" db:"date" validate:"required"`
	UserId      int64     `json:"userId" db:"user_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type TransactionFilter struct {
	UserId    int64
	Category  string
	Type      string
	StartDate *time.Time
	EndDate   *time.Time
	Order     string
	Limit     int
	Offset    int
}

type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
}

type User struct {
	ID           int64     `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	Name         string    `db:"name" json:"name"`
	PasswordHash string    `db:"password_hash" json:"-"`
	CreatedAt    time.Time `db:"createdAt" json:"createdAt"`
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type Claims struct {
	UserID int64 `json:"userid"`
	jwt.RegisteredClaims
}
