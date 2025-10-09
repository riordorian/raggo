package execute

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"boilerplate/internal/domain/executor"
)

func New(repo executor.ExecutorRepositoryInterface, secretKey string) UseCaseInterface {
	return &UseCase{
		repo:      repo,
		secretKey: secretKey,
	}
}

func (uc *UseCase) Execute(request *executor.ExecuteRequest) (*executor.ExecuteResponse, error) {
	// Validate HMAC
	if err := uc.validateHMAC(request); err != nil {
		return &executor.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("HMAC validation failed: %v", err),
		}, nil
	}

	// Validate timestamp (prevent replay attacks)
	if err := uc.validateTimestamp(request.Timestamp); err != nil {
		return &executor.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("Timestamp validation failed: %v", err),
		}, nil
	}

	// Execute SQL based on query type
	return uc.executeSQL(request.SQL)
}

func (uc *UseCase) validateHMAC(request *executor.ExecuteRequest) error {

	// Create message to sign: sql + timestamp
	message := fmt.Sprintf("%s:%d", request.SQL, request.Timestamp)

	// Calculate expected HMAC
	mac := hmac.New(sha256.New, []byte(uc.secretKey))
	mac.Write([]byte(message))
	expectedHMAC := hex.EncodeToString(mac.Sum(nil))

	// Compare with provided HMAC
	if !hmac.Equal([]byte(expectedHMAC), []byte(request.HMAC)) {
		return fmt.Errorf("HMAC mismatch")
	}

	return nil
}

func (uc *UseCase) validateTimestamp(timestamp int64) error {
	now := time.Now().Unix()

	// Allow 5 minutes tolerance
	tolerance := int64(30) // 30 seconds

	if timestamp < now-tolerance || timestamp > now+tolerance {
		return fmt.Errorf("timestamp out of range")
	}

	return nil
}

func (uc *UseCase) executeSQL(sqlQuery string) (*executor.ExecuteResponse, error) {
	// Normalize SQL query
	sqlQuery = strings.TrimSpace(sqlQuery)

	// Check if it's a SELECT query (read operation)

	tokens := strings.Fields(strings.ToUpper(sqlQuery))
	if len(tokens) > 0 {
		switch tokens[0] {
		case "SELECT", "SHOW", "DESCRIBE", "EXPLAIN":
			return uc.executeQuery(sqlQuery)
		}
	}

	// Otherwise, it's a command (write operation)
	return uc.executeCommand(sqlQuery)
}

func (uc *UseCase) executeQuery(sqlQuery string) (*executor.ExecuteResponse, error) {
	data, err := uc.repo.ExecuteQuery(sqlQuery)
	if err != nil {
		return &executor.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("Query execution failed: %v", err),
		}, nil
	}

	return &executor.ExecuteResponse{
		Success: true,
		Data:    data,
	}, nil
}

func (uc *UseCase) executeCommand(sqlQuery string) (*executor.ExecuteResponse, error) {
	rowsAffected, lastInsertID, err := uc.repo.ExecuteCommand(sqlQuery)
	if err != nil {
		return &executor.ExecuteResponse{
			Success: false,
			Error:   fmt.Sprintf("Command execution failed: %v", err),
		}, nil
	}

	return &executor.ExecuteResponse{
		Success:      true,
		RowsAffected: rowsAffected,
		LastInsertID: lastInsertID,
	}, nil
}
