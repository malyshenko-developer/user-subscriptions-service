# User Subscriptions Service

RESTful сервис для управления онлайн-подписками пользователей.

## Stack
- Go
- Gin
- GORM
- PostgreSQL
- Swagger
- Docker / Docker Compose

## Features
- CRUDL для подписок
- Подсчёт стоимости подписок за период с фильтрацией по user_id и service_name
- Swagger-документация
- Логирование HTTP-запросов
- Миграции базы данных
- Запуск через Docker Compose

## Environment variables
- PORT=8080
- LOG_LEVEL=info
- DB_URL=postgres://postgres:postgres@postgres:5432/subscriptions?sslmode=disable

## Run with Docker
docker compose up --build

## Swagger
http://localhost:8080/swagger/index.html

## API examples

### Healthcheck
```bash
curl -i http://localhost:8080/health
```

### Create subscription
```bash
curl -i -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name":"Yandex Plus",
    "price":400,
    "user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date":"07-2025"
  }'
```

### Get subscription by ID
```bash
curl -i http://localhost:8080/api/v1/subscriptions/<id>
```

### Get subscriptions by user_id
```bash
curl -i "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

### Sum subscriptions by period
```bash
curl -i "http://localhost:8080/api/v1/subscriptions/sum?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus&start_date=07-2025&end_date=12-2025"
```

### Update subscription
```bash
curl -i -X PUT http://localhost:8080/api/v1/subscriptions/<id> \
  -H "Content-Type: application/json" \
  -d '{
    "service_name":"Yandex Plus",
    "price":550,
    "user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date":"08-2025"
  }'
```

### Delete subscription
```bash
curl -i -X DELETE http://localhost:8080/api/v1/subscriptions/<id>
```