package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Пример клиента для тестирования SQL executor
func main() {
	// Конфигурация
	baseURL := "localhost:8080"
	secretKey := "your-secret-key-here"

	// Пример SQL запроса
	// sqlQuery := "SELECT * from test;"
	sqlQuery := "SELECT * from test;"
	queries := []string{
		"SELECT * from test;",
		"SHOW TABLES;",
		"INSERT INTO test (id, name) VALUES (999999, 'test');",
		"UPDATE test SET name = 'test2' WHERE id = 999999;",
		"DELETE FROM test WHERE id = 1;",
		"SELECT * from test;",
	}

	for _, query := range queries {
		sqlQuery = query

		// Создаем timestamp
		timestamp := time.Now().Unix()

		// Создаем HMAC подпись
		message := fmt.Sprintf("%s:%d", sqlQuery, timestamp)
		mac := hmac.New(sha256.New, []byte(secretKey))
		mac.Write([]byte(message))
		hmacSignature := hex.EncodeToString(mac.Sum(nil))

		// Создаем запрос
		request := map[string]interface{}{
			"sql":       sqlQuery,
			"hmac":      hmacSignature,
			"timestamp": timestamp,
		}

		// Конвертируем в JSON
		jsonData, err := json.Marshal(request)
		if err != nil {
			fmt.Printf("Error marshaling request: %v\n", err)
			return
		}

		resp, err := http.Post(baseURL+"/execute", "application/json",
			// Отправляем запрос
			bytes.NewReader(jsonData))
		if err != nil {
			fmt.Printf("Error sending request: %v\n", err)
			return
		}
		defer resp.Body.Close()

		// Читаем ответ
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Error reading response: %v\n", err)
			return
		}

		fmt.Printf("Status: %s\n", resp.Status)
		fmt.Printf("Response: %s\n", string(body))
	}
}
