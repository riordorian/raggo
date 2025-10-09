package executor

type ExecuteRequest struct {
	SQL       string `json:"sql" validate:"required"`
	HMAC      string `json:"hmac" validate:"required"`
	Timestamp int64  `json:"timestamp" validate:"required"`
}

type ExecuteResponse struct {
	Success      bool        `json:"success"`
	Data         interface{} `json:"data,omitempty"`
	Error        string      `json:"error,omitempty"`
	RowsAffected int64       `json:"rows_affected,omitempty"`
	LastInsertID int64       `json:"last_insert_id,omitempty"`
}

type ExecutorRepositoryInterface interface {
	ExecuteQuery(sql string) ([]map[string]interface{}, error)
	ExecuteCommand(sql string) (int64, int64, error) // rowsAffected, lastInsertId, error
}

type ExecutorServiceInterface interface {
	ValidateHMAC(request *ExecuteRequest, secretKey string) error
	ExecuteSQL(request *ExecuteRequest) (*ExecuteResponse, error)
}
