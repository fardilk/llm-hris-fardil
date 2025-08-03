package db

import (
	"database/sql"
	"log"

	"github.com/fardilk/llm-hris-fardil/models"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connStr := "host=localhost port=5432 user=postgres password=fardil123 dbname=hris_fardil sslmode=disable"
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}
}

func InsertEmployee(emp models.Employee) error {
	_, err := DB.Exec("INSERT INTO employees (name, age, department_id, position_id, client_id) VALUES ($1, $2, $3, $4, $5)", emp.Name, emp.Age, emp.DepartmentID, emp.PositionID, emp.ClientID)
	return err
}

func GetEmployeeByName(name string) (models.Employee, error) {
	var emp models.Employee
	err := DB.QueryRow("SELECT id, name, age, department_id, position_id, client_id FROM employees WHERE name = $1", name).Scan(&emp.ID, &emp.Name, &emp.Age, &emp.DepartmentID, &emp.PositionID, &emp.ClientID)
	return emp, err
}
