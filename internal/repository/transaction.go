package repository

import (
	"context"
	"errors"
	"financial-tracker/internal/models"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx models.Transaction, userId int64) (models.Transaction, error)

	GetAll(ctx context.Context, filter models.TransactionFilter, userId int64) ([]models.Transaction, error)

	GetByID(ctx context.Context, userId int64, id int64) (*models.Transaction, error)

	Update(ctx context.Context, userId int64, id int64, tx models.Transaction) error

	Delete(ctx context.Context, userId int64, id int64) error

	GetBalance(ctx context.Context, userId int64) (float64, error)

	GetStatsByCategory(ctx context.Context, userId int64, start, end time.Time) ([]models.CategoryStat, error)

	CreateUser(ctx context.Context, email string, name string, passwordHash string) (int64, error)

	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type PostgresRepo struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

func NewPostgresRepo(pool *pgxpool.Pool, logger *slog.Logger) *PostgresRepo {
	return &PostgresRepo{
		db:     pool,
		logger: logger,
	}
}

func (r *PostgresRepo) Create(ctx context.Context, tx models.Transaction, userId int64) (models.Transaction, error) {
	sql := `INSERT INTO transactions (amount, type, category, description, date, user_id)
            VALUES ($1, $2, $3, $4, $5, $6)
            RETURNING id, user_id, created_at`
	err := r.db.QueryRow(ctx, sql,
		tx.Amount, tx.Type, tx.Category, tx.Description, tx.Date, userId).
		Scan(&tx.ID, &tx.UserId, &tx.CreatedAt)
	return tx, err
}

func (r *PostgresRepo) GetAll(ctx context.Context, filter models.TransactionFilter, userId int64) ([]models.Transaction, error) {
	sql := `SELECT id, amount, type, category, description, date, user_id, created_at
	        FROM transactions
	        WHERE user_id = $1`
	args := []interface{}{userId}
	argIdx := 2

	if filter.Category != "" {
		sql += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, filter.Category)
		argIdx++
	}
	if filter.Type != "" {
		sql += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, filter.Type)
		argIdx++
	}
	if filter.StartDate != nil && !filter.StartDate.IsZero() {
		sql += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, *filter.StartDate)
		argIdx++
	}
	if filter.EndDate != nil && !filter.EndDate.IsZero() {
		sql += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, *filter.EndDate)
		argIdx++
	}

	order := "DESC"
	if filter.Order == "asc" {
		order = "ASC"
	}
	sql += fmt.Sprintf(" ORDER BY date %s", order)

	if filter.Limit > 0 {
		sql += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}
	if filter.Offset > 0 {
		sql += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
		argIdx++
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.Transaction{}
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Type, &tx.Category,
			&tx.Description, &tx.Date, &tx.UserId, &tx.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, tx)
	}
	return result, rows.Err()
}

func (r *PostgresRepo) GetByID(ctx context.Context, userId int64, id int64) (*models.Transaction, error) {
	sql := `SELECT id, amount, type, category, description, date, user_id, created_at
	        FROM transactions
	        WHERE user_id = $1 AND id = $2`
	var tx models.Transaction
	err := r.db.QueryRow(ctx, sql, userId, id).Scan(
		&tx.ID, &tx.Amount, &tx.Type, &tx.Category,
		&tx.Description, &tx.Date, &tx.UserId, &tx.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *PostgresRepo) Update(ctx context.Context, userId int64, id int64, tx models.Transaction) error {
	sql := `UPDATE transactions
	        SET amount = $3, type = $4, category = $5, description = $6, date = $7
	        WHERE user_id = $1 AND id = $2`
	result, err := r.db.Exec(ctx, sql, userId, id,
		tx.Amount, tx.Type, tx.Category, tx.Description, tx.Date)
	if err != nil {
		r.logger.Error("failed to update transaction", "error", err)
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepo) Delete(ctx context.Context, userId int64, id int64) error {
	sql := `DELETE FROM transactions WHERE user_id = $1 AND id = $2`
	result, err := r.db.Exec(ctx, sql, userId, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepo) GetBalance(ctx context.Context, userId int64) (float64, error) {
	sql := `SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)
	        FROM transactions WHERE user_id = $1`
	var balance float64
	err := r.db.QueryRow(ctx, sql, userId).Scan(&balance)
	if err != nil {
		return 0, err
	}
	return balance, nil
}

func (r *PostgresRepo) GetStatsByCategory(ctx context.Context, userId int64, start, end time.Time) ([]models.CategoryStat, error) {
	sql := `SELECT category,
	               SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END) AS total,
	               COUNT(*) AS count
	        FROM transactions
	        WHERE user_id = $1
	          AND ($2::date = '0001-01-01'::date OR date >= $2::date)
	          AND ($3::date = '0001-01-01'::date OR date <= $3::date)
	        GROUP BY category
	        ORDER BY category`
	rows, err := r.db.Query(ctx, sql, userId, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.CategoryStat{}
	for rows.Next() {
		var cat string
		var total float64
		var count int
		if err := rows.Scan(&cat, &total, &count); err != nil {
			return nil, err
		}
		result = append(result, models.CategoryStat{
			Category: cat,
			Total:    total,
			Count:    count,
		})
	}
	return result, rows.Err()
}

func (r *PostgresRepo) CreateUser(ctx context.Context, email, name, passwordHash string) (int64, error) {
	sql := `INSERT INTO users (email, name, password_hash) VALUES ($1, $2, $3) RETURNING id`
	var id int64
	err := r.db.QueryRow(ctx, sql, email, name, passwordHash).Scan(&id)
	if err != nil {
		r.logger.Error("failed to create user", "email", email, "error", err)
		return 0, err
	}
	return id, nil
}

func (r *PostgresRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	sql := `SELECT id, email, name, password_hash, created_at FROM users WHERE email = $1`
	var user models.User
	err := r.db.QueryRow(ctx, sql, email).Scan(
		&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
