package handlers

import (
	"encoding/json"
	"errors"
	"financial-tracker/internal/auth"
	"financial-tracker/internal/models"
	"financial-tracker/internal/repository"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type TransactionHandler struct {
	repo     repository.TransactionRepository
	logger   *slog.Logger
	validate *validator.Validate
}

func NewTransactionHandler(repo repository.TransactionRepository, logger *slog.Logger, validate *validator.Validate) *TransactionHandler {
	return &TransactionHandler{repo: repo, logger: logger, validate: validate}
}

// Create godoc
// @Summary Создать транзакцию
// @Security BearerAuth
// @Tags transactions
// @Accept json
// @Produce json
// @Param request body models.Transaction true "Данные транзакции"
// @Success 201 {object} models.Transaction
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transactions [post]

func (h *TransactionHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodPost {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		var tx models.Transaction
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			h.logger.Warn("failed to decode request body", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if err := h.validate.Struct(tx); err != nil {
			h.logger.Warn("validation failed", "error", err)
			http.Error(w, "Invalid transaction data: "+err.Error(), http.StatusBadRequest)
			return
		}

		if tx.Amount <= 0 || tx.Date.IsZero() || tx.Category == "" {
			h.logger.Warn("validation failed", "amount", tx.Amount, "date", tx.Date, "category", tx.Category)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		createdTx, err := h.repo.Create(r.Context(), tx, userId)
		if err != nil {
			h.logger.Error("failed to create transaction", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(createdTx); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// GetAll godoc
// @Summary Получить список транзакций
// @Security BearerAuth
// @Tags transactions
// @Accept json
// @Produce json
// @Param category query string false "Фильтр по категории"
// @Param type query string false "Фильтр по типу (income/expense)"
// @Param startDate query string false "Начальная дата (YYYY-MM-DD)"
// @Param endDate query string false "Конечная дата (YYYY-MM-DD)"
// @Param limit query int false "Количество записей (по умолчанию 10)"
// @Param offset query int false "Смещение для пагинации"
// @Param order query string false "Сортировка по дате (asc/desc, по умолчанию desc)"
// @Success 200 {array} models.Transaction
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transactions [get]

func (h *TransactionHandler) GetAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodGet {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		query := r.URL.Query()
		startDate := query.Get("startDate")
		var parsedStartDate *time.Time
		if startDate != "" {
			date, err := time.Parse("2006-01-02", startDate)
			if err != nil {
				h.logger.Warn("invalid startDate", "value", startDate, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			parsedStartDate = &date
		}

		endDate := query.Get("endDate")
		var parsedEndDate *time.Time
		if endDate != "" {
			date, err := time.Parse("2006-01-02", endDate)
			if err != nil {
				h.logger.Warn("invalid endDate", "value", endDate, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			parsedEndDate = &date
		}

		limit := 10
		if limitStr := query.Get("limit"); limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			} else {
				h.logger.Warn("invalid limit", "value", limitStr, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}

		offset := 0
		if offsetStr := query.Get("offset"); offsetStr != "" {
			if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
				offset = o
			} else {
				h.logger.Warn("invalid offset", "value", offsetStr, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}

		filter := models.TransactionFilter{
			Category:  query.Get("category"),
			Type:      query.Get("type"),
			StartDate: parsedStartDate,
			EndDate:   parsedEndDate,
			Order:     query.Get("order"),
			Limit:     limit,
			Offset:    offset,
		}

		transactions, err := h.repo.GetAll(r.Context(), filter, userId)
		if err != nil {
			h.logger.Error("failed to fetch transactions", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(transactions); err != nil {
			h.logger.Error("failed to encode response", "error", err)
			return
		}
	}
}

// GetByID godoc
// @Summary Получить транзакцию по ID
// @Security BearerAuth
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path int true "ID транзакции"
// @Success 200 {object} models.Transaction
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transactions/{id} [get]

func (h *TransactionHandler) GetByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodGet {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		idStr := r.PathValue("id")
		if idStr == "" {
			h.logger.Warn("missing id")
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			h.logger.Warn("invalid id", "value", idStr, "error", err)
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		tx, err := h.repo.GetByID(r.Context(), userId, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				h.logger.Warn("transaction not found", "id", id)
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.logger.Error("failed to get transaction by id", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(tx); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// Update godoc
// @Summary Обновить транзакцию
// @Security BearerAuth
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path int true "ID транзакции"
// @Param request body models.Transaction true "Данные транзакции"
// @Success 200 {object} models.Transaction
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transactions/{id} [put]

func (h *TransactionHandler) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodPut {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		idStr := r.PathValue("id")
		if idStr == "" {
			h.logger.Warn("missing id")
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			h.logger.Warn("invalid id", "value", idStr, "error", err)
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		var tx models.Transaction
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			h.logger.Warn("failed to decode request body", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if tx.Amount <= 0 || tx.Date.IsZero() || tx.Category == "" || (tx.Type != "income" && tx.Type != "expense") {
			h.logger.Warn("validation failed", "amount", tx.Amount, "date", tx.Date, "category", tx.Category, "type", tx.Type)
			http.Error(w, "invalid transaction data", http.StatusBadRequest)
			return
		}

		if err := h.repo.Update(r.Context(), userId, id, tx); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				h.logger.Warn("transaction not found for update", "id", id)
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.logger.Error("failed to update transaction", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		updatedTx, err := h.repo.GetByID(r.Context(), userId, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				h.logger.Warn("transaction disappeared after update", "id", id)
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.logger.Error("failed to fetch updated transaction", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(updatedTx); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// Delete godoc
// @Summary Удалить транзакцию
// @Security BearerAuth
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path int true "ID транзакции"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transactions/{id} [delete]

func (h *TransactionHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodDelete {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		idStr := r.PathValue("id")
		if idStr == "" {
			h.logger.Warn("missing id")
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			h.logger.Warn("invalid id", "value", idStr, "error", err)
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		if err := h.repo.Delete(r.Context(), userId, id); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				h.logger.Warn("transaction not found for delete", "id", id)
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			h.logger.Error("failed to delete transaction", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// GetBalance godoc
// @Summary Получить текущий баланс
// @Security BearerAuth
// @Tags balance
// @Accept json
// @Produce json
// @Success 200 {object} map[string]float64
// @Failure 500 {object} map[string]string
// @Router /balance [get]

func (h *TransactionHandler) GetBalance() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		if r.Method != http.MethodGet {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		userId := r.Context().Value(auth.UserIdKey).(int64)

		balance, err := h.repo.GetBalance(r.Context(), userId)
		if err != nil {
			h.logger.Error("failed to get balance", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(map[string]float64{"balance": balance}); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// GetCategoryStats godoc
// @Summary Получить статистику по категориям за период
// @Security BearerAuth
// @Tags stats
// @Accept json
// @Produce json
// @Param start_date query string false "Начальная дата (YYYY-MM-DD)"
// @Param end_date query string false "Конечная дата (YYYY-MM-DD)"
// @Success 200 {array} models.CategoryStat
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /stats/categories [get]

func (h *TransactionHandler) GetCategoryStats() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		userId := r.Context().Value(auth.UserIdKey).(int64)

		startDateStr := r.URL.Query().Get("start_date")
		endDateStr := r.URL.Query().Get("end_date")

		var startDate, endDate time.Time
		if startDateStr != "" {
			t, err := time.Parse("2006-01-02", startDateStr)
			if err != nil {
				h.logger.Warn("invalid start_date", "value", startDateStr, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			startDate = t
		}
		if endDateStr != "" {
			t, err := time.Parse("2006-01-02", endDateStr)
			if err != nil {
				h.logger.Warn("invalid end_date", "value", endDateStr, "error", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			endDate = t
		}

		stats, err := h.repo.GetStatsByCategory(r.Context(), userId, startDate, endDate)
		if err != nil {
			h.logger.Error("failed to get stats by category", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(stats); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// CreateUser godoc
// @Summary Регистрация нового пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "Данные пользователя"
// @Success 201 {object} map[string]int64
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /registration [post]

func (h *TransactionHandler) CreateUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			h.logger.Warn("method not allowed", "method", r.Method, "url", r.URL.Path)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		var req models.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.logger.Error("failed to decode request body", "error", err)
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if err := h.validate.Struct(req); err != nil {
			h.logger.Warn("validation failed", "error", err)
			http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			h.logger.Error("failed to hash password", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		passwordHash := string(hashedPassword)

		userID, err := h.repo.CreateUser(r.Context(), req.Email, req.Name, passwordHash)
		if err != nil {
			h.logger.Error("failed to create user", "error", err)
			http.Error(w, "user already exists or invalid data", http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]int64{"id": userID}); err != nil {
			h.logger.Error("failed to encode response", "error", err)
		}
	}
}

// LoginHandler godoc
// @Summary Авторизация пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Учётные данные"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /login [post]

func (h *TransactionHandler) LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		var req models.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		if err := h.validate.Struct(req); err != nil {
			h.logger.Warn("validation failed", "error", err)
			http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
			return
		}

		user, err := h.repo.GetUserByEmail(r.Context(), req.Email)
		if err != nil || user == nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		token, err := auth.GenerateToken(user.ID)
		if err != nil {
			h.logger.Error("failed to generate token", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	}
}
