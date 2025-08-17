package db

import (
	"github.com/fardilk/llm-hris-fardil/models"
)

func CreatePosition(pos models.Position) error {
	_, err := ExecWithLog(`INSERT INTO positions (name) VALUES ($1)`, pos.Name)
	return err
}

func GetPositionByID(id int) (models.Position, error) {
	var pos models.Position
	err := QueryRowWithLog(`SELECT id, name FROM positions WHERE id = $1`, id).Scan(&pos.ID, &pos.Name)
	return pos, err
}

func GetAllPositions() ([]models.Position, error) {
	rows, err := QueryWithLog(`SELECT id, name FROM positions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var positions []models.Position
	for rows.Next() {
		var pos models.Position
		if err := rows.Scan(&pos.ID, &pos.Name); err != nil {
			return nil, err
		}
		positions = append(positions, pos)
	}
	return positions, nil
}

func UpdatePosition(pos models.Position) error {
	_, err := ExecWithLog(`UPDATE positions SET name=$1 WHERE id=$2`, pos.Name, pos.ID)
	return err
}

func DeletePosition(id int) error {
	_, err := ExecWithLog(`DELETE FROM positions WHERE id=$1`, id)
	return err
}
