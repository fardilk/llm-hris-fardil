package db

import (
	"database/sql"

	"github.com/fardilk/llm-hris-fardil/models"
)

func GetDepartmentByName(name string) (models.Department, error) {
	var dept models.Department
	err := DB.QueryRow("SELECT id, name FROM departments WHERE LOWER(name) = LOWER($1) LIMIT 1", name).Scan(&dept.ID, &dept.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return dept, nil // Not found, return zero value
		}
		return dept, err
	}
	return dept, nil
}
