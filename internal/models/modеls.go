package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Transaction struct {
	ID          int64     `db:"id" json:"id"`
	Amount      float64   `db:"amount" json:"amount"`
	Type        string    `db:"type" json:"type"`
	Category    string    `db:"category" json:"category"`
	Description string    `db:"description" json:"description"`
	Date        time.Time `db:"date" json:"date"`
	UserId      int64     `db:"user_id" json:"userId"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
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
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID int64 `json:"userid"`
	jwt.RegisteredClaims
}
