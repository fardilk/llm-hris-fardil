package db

import (
	"database/sql"

	"github.com/fardilk/llm-hris-fardil/models"
)

func GetPositionByName(name string) (models.Position, error) {
	var pos models.Position
	err := DB.QueryRow("SELECT id, name FROM positions WHERE LOWER(name) = LOWER($1) LIMIT 1", name).Scan(&pos.ID, &pos.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return pos, nil // Not found, return zero value
		}
		return pos, err
	}
	return pos, nil
}
