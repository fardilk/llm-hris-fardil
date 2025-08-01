package db

import (
    "database/sql"
    _ "github.com/lib/pq"
    "log"
    "home/tw-fardil/Documents/Fardil/Project/go-llm-agent-employee/models"
)

var DB *sql.DB

func InitDB(connStr string) {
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
    _, err := DB.Exec("INSERT INTO employees (name, age, department) VALUES ($1, $2, $3)", emp.Name, emp.Age, emp.Department)
    return err
}

func GetEmployeeByName(name string) (models.Employee, error) {
    var emp models.Employee
    err := DB.QueryRow("SELECT id, name, age, department FROM employees WHERE name = $1", name).Scan(&emp.ID, &emp.Name, &emp.Age, &emp.Department)
    return emp, err
}
package db
