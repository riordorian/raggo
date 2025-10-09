# SQL Executor

HTTP сервис для выполнения SQL запросов с HMAC аутентификацией.

## Возможности

- Выполнение SQL запросов через HTTP API
- HMAC подпись для безопасности запросов
- Защита от replay атак (проверка timestamp)
- Поддержка MySQL базы данных
- Разделение SELECT запросов и команд (INSERT, UPDATE, DELETE)

## Конфигурация

Создайте файл `.env` или `.env.local`:

```bash
HTTP_ADDR=:8080
MYSQL_DSN=root:password@tcp(localhost:3306)/your_database?charset=utf8mb4&parseTime=True&loc=Local
HMAC_SECRET=your-secret-key-here
```

## Запуск

```bash
go run cmd/app/main.go
```

## API

### POST /execute

Выполняет SQL запрос.

**Запрос:**
```json
{
  "sql": "SELECT * FROM users WHERE id = 1",
  "hmac": "подпись_hmac",
  "timestamp": 1640995200
}
```

**Ответ для SELECT запросов:**
```json
{
  "success": true,
  "data": [
    {"id": 1, "name": "John", "email": "john@example.com"}
  ]
}
```

**Ответ для команд (INSERT, UPDATE, DELETE):**
```json
{
  "success": true,
  "rows_affected": 1,
  "last_insert_id": 0
}
```

**Ответ при ошибке:**
```json
{
  "success": false,
  "error": "Описание ошибки"
}
```

## Генерация HMAC подписи

HMAC подпись создается на основе:
- SQL запроса
- Timestamp (Unix timestamp)
- Секретного ключа

Алгоритм:
1. Создать сообщение: `sql:timestamp`
2. Вычислить HMAC-SHA256 с секретным ключом
3. Преобразовать в hex строку

Пример на Go:
```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "time"
)

func generateHMAC(sql, secretKey string, timestamp int64) string {
    message := fmt.Sprintf("%s:%d", sql, timestamp)
    mac := hmac.New(sha256.New, []byte(secretKey))
    mac.Write([]byte(message))
    return hex.EncodeToString(mac.Sum(nil))
}

// Использование
sql := "SELECT 1"
secretKey := "your-secret-key"
timestamp := time.Now().Unix()
hmac := generateHMAC(sql, secretKey, timestamp)
```

## Безопасность

- HMAC подпись проверяется на каждом запросе
- Timestamp должен быть в пределах 30 секунд от текущего времени
- Рекомендуется использовать HTTPS в продакшене
- Секретный ключ должен быть надежным и храниться в безопасности

## Тестирование

Используйте `example_client.go` для тестирования:

```bash
go run example_client.go
```

Не забудьте обновить `secretKey` в примере на тот же, что используется в сервисе.
