# Order Service

Демонстрационный микросервис на Go с Kafka, PostgreSQL и кэшем.

## Требования
- Go 1.21+
- Docker и Docker Compose
- Git

## Установка
1. Клонируйте репозиторий:
   ```bash
   git clone <repository_url>
   cd order-service
   ```

2. Установите зависимости:
   ```bash
   go mod tidy
   ```

3. Запустите инфраструктуру:
   ```bash
   docker-compose up -d
   ```

4. Примените миграции (через psql или pgAdmin):
   ```bash
   psql -h localhost -U user -d orders_db -f internal/db/migrations.sql
   ```

5. Запустите сервис:
   ```bash
   go run cmd/main.go
   ```

## Тестирование
1. Отправьте тестовое сообщение в Kafka:
   ```bash
   go run producer.go
   ```

2. Проверьте API:
   ```bash
   curl http://localhost:8081/order/b563feb7b2b84b6test
   ```

3. Откройте `web/index.html` в браузере, введите ID заказа (например, `b563feb7b2b84b6test`).

## Структура
- `cmd/main.go`: Точка входа.
- `internal/db`: Подключение к PostgreSQL, миграции, запросы.
- `internal/kafka`: Kafka consumer.
- `internal/cache`: Thread-safe кэш.
- `internal/models`: Структуры данных.
- `internal/handlers`: HTTP-обработчики.
- `web`: Статические файлы интерфейса.

## Примечания
- Сервис использует sync.Map для кэширования.
- Обработка ошибок: игнорирует невалидные сообщения, использует транзакции.
- Graceful shutdown для корректного завершения.