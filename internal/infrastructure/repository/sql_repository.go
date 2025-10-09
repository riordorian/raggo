package repository

import (
	"boilerplate/internal/domain/executor"

	"gorm.io/gorm"
)

type SQLGormRepository struct {
	db *gorm.DB
}

func NewSQLGormRepository(db *gorm.DB) executor.ExecutorRepositoryInterface {
	return &SQLGormRepository{db: db}
}

func (r *SQLGormRepository) ExecuteQuery(sql string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := r.db.Raw(sql).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *SQLGormRepository) ExecuteCommand(sql string) (int64, int64, error) {
	result := r.db.Exec(sql)
	if result.Error != nil {
		return 0, 0, result.Error
	}

	rowsAffected := result.RowsAffected
	lastInsertId := int64(0) // GORM doesn't provide LastInsertId directly

	return rowsAffected, lastInsertId, nil
}
