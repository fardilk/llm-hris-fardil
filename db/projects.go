package db

import (
	"github.com/fardilk/llm-hris-fardil/models"
)

func CreateProject(proj models.Project) error {
	_, err := DB.Exec(`INSERT INTO projects (name, client_id) VALUES ($1, $2)`, proj.Name, proj.ClientID)
	return err
}

func GetProjectByID(id int) (models.Project, error) {
	var proj models.Project
	err := DB.QueryRow(`SELECT id, name, client_id FROM projects WHERE id = $1`, id).Scan(&proj.ID, &proj.Name, &proj.ClientID)
	return proj, err
}

func GetAllProjects() ([]models.Project, error) {
	rows, err := DB.Query(`SELECT id, name, client_id FROM projects`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []models.Project
	for rows.Next() {
		var proj models.Project
		if err := rows.Scan(&proj.ID, &proj.Name, &proj.ClientID); err != nil {
			return nil, err
		}
		projects = append(projects, proj)
	}
	return projects, nil
}

func UpdateProject(proj models.Project) error {
	_, err := DB.Exec(`UPDATE projects SET name=$1, client_id=$2 WHERE id=$3`, proj.Name, proj.ClientID, proj.ID)
	return err
}

func DeleteProject(id int) error {
	_, err := DB.Exec(`DELETE FROM projects WHERE id=$1`, id)
	return err
}
