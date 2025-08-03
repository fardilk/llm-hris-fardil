package db

import (
	"github.com/fardilk/llm-hris-fardil/models"
)

func UpdateEmployeeProject(employeeID int, oldProjectID int, newProjectID int) error {
	_, err := DB.Exec(`UPDATE employee_projects SET project_id = $3 WHERE employee_id = $1 AND project_id = $2`, employeeID, oldProjectID, newProjectID)
	return err
}

func CreateEmployeeProject(ep models.EmployeeProject) error {
	_, err := DB.Exec(`INSERT INTO employee_projects (employee_id, project_id) VALUES ($1, $2)`, ep.EmployeeID, ep.ProjectID)
	return err
}

func GetEmployeeProject(employeeID, projectID int) (models.EmployeeProject, error) {
	var ep models.EmployeeProject
	err := DB.QueryRow(`SELECT employee_id, project_id FROM employee_projects WHERE employee_id = $1 AND project_id = $2`, employeeID, projectID).Scan(&ep.EmployeeID, &ep.ProjectID)
	return ep, err
}

func GetAllEmployeeProjects() ([]models.EmployeeProject, error) {
	rows, err := DB.Query(`SELECT employee_id, project_id FROM employee_projects`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var eps []models.EmployeeProject
	for rows.Next() {
		var ep models.EmployeeProject
		if err := rows.Scan(&ep.EmployeeID, &ep.ProjectID); err != nil {
			return nil, err
		}
		eps = append(eps, ep)
	}
	return eps, nil
}

func DeleteEmployeeProject(employeeID, projectID int) error {
	_, err := DB.Exec(`DELETE FROM employee_projects WHERE employee_id=$1 AND project_id=$2`, employeeID, projectID)
	return err
}
