package db

import (
	"github.com/fardilk/llm-hris-fardil/models"
)

func GetClientByName(name string) (models.Client, error) {
	var cli models.Client
	err := QueryRowWithLog(`SELECT id, name FROM clients WHERE name = $1`, name).Scan(&cli.ID, &cli.Name)
	return cli, err
}

func CreateClient(cli models.Client) error {
	_, err := ExecWithLog(`INSERT INTO clients (name) VALUES ($1)`, cli.Name)
	return err
}

func GetClientByID(id int) (models.Client, error) {
	var cli models.Client
	err := QueryRowWithLog(`SELECT id, name FROM clients WHERE id = $1`, id).Scan(&cli.ID, &cli.Name)
	return cli, err
}

func GetAllClients() ([]models.Client, error) {
	rows, err := QueryWithLog(`SELECT id, name FROM clients`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var clients []models.Client
	for rows.Next() {
		var cli models.Client
		if err := rows.Scan(&cli.ID, &cli.Name); err != nil {
			return nil, err
		}
		clients = append(clients, cli)
	}
	return clients, nil
}

// EmployeesPerClient returns a map of client name -> list of employee names
func EmployeesPerClient() (map[string][]string, error) {
	rows, err := QueryWithLog(`
		SELECT c.name, e.name
		FROM clients c
		JOIN employees e ON e.client_id = c.id
		ORDER BY c.name, e.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var cName, eName string
		if err := rows.Scan(&cName, &eName); err != nil {
			return nil, err
		}
		out[cName] = append(out[cName], eName)
	}
	return out, nil
}

func UpdateClient(cli models.Client) error {
	_, err := ExecWithLog(`UPDATE clients SET name=$1 WHERE id=$2`, cli.Name, cli.ID)
	return err
}

func DeleteClient(id int) error {
	_, err := ExecWithLog(`DELETE FROM clients WHERE id=$1`, id)
	return err
}
