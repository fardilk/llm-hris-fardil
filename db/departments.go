package db

import (
	"github.com/fardilk/llm-hris-fardil/models"
)

func CreateDepartment(dep models.Department) error {
	_, err := ExecWithLog(`INSERT INTO departments (name) VALUES ($1)`, dep.Name)
	return err
}

func GetDepartmentByID(id int) (models.Department, error) {
	var dep models.Department
	err := QueryRowWithLog(`SELECT id, name FROM departments WHERE id = $1`, id).Scan(&dep.ID, &dep.Name)
	return dep, err
}

func GetAllDepartments() ([]models.Department, error) {
	rows, err := QueryWithLog(`SELECT id, name FROM departments`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var departments []models.Department
	for rows.Next() {
		var dep models.Department
		if err := rows.Scan(&dep.ID, &dep.Name); err != nil {
			return nil, err
		}
		departments = append(departments, dep)
	}
	return departments, nil
}

func UpdateDepartment(dep models.Department) error {
	_, err := ExecWithLog(`UPDATE departments SET name=$1 WHERE id=$2`, dep.Name, dep.ID)
	return err
}

func DeleteDepartment(id int) error {
	_, err := ExecWithLog(`DELETE FROM departments WHERE id=$1`, id)
	return err
}
