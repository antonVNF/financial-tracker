package handlers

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
func _() {}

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
func _() {}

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
func _() {}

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
func _() {}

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
func _() {}

// @Summary Получить текущий баланс
// @Security BearerAuth
// @Tags balance
// @Accept json
// @Produce json
// @Success 200 {object} map[string]float64
// @Failure 500 {object} map[string]string
// @Router /balance [get]
func _() {}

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
func _() {}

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
func _() {}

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
func _() {}
