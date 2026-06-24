# Financial Tracker

Backend-сервис для учёта личных финансов (доходы/расходы) на Go с JWT-аутентификацией, PostgreSQL и Docker.

## Технологии

- Go 1.25
- PostgreSQL 18
- JWT (golang-jwt)
- pgx (драйвер для PostgreSQL)
- slog (структурированное логирование)
- Docker / Docker Compose
- golang-migrate (миграции)

## Запуск

### Через Docker (рекомендуется)

```bash
docker-compose up -d --build