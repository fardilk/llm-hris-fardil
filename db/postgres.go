package db

import (
	"database/sql"
	"log"
	"os"

	"github.com/fardilk/llm-hris-fardil/models"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	// use DATABASE_URL from environment
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL not set")
	}

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("failed to open DB:", err)
	}
	if err := DB.Ping(); err != nil {
		log.Fatal("failed to connect DB:", err)
	}
	// Ensure schema for new features
	if err := ensureDutyAssignmentsSchema(); err != nil {
		log.Fatal(err)
	}
	// Ensure pg_trgm for fuzzy matching
	if err := ensurePgTrgm(); err != nil {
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

// EnsureDutyAssignments allows triggering the DDL explicitly from an endpoint.
func EnsureDutyAssignments() error {
	return ensureDutyAssignmentsSchema()
}

// ensureDutyAssignmentsSchema creates required extension, table and constraints if missing.
func ensureDutyAssignmentsSchema() error {
	// Enable btree_gist for exclusion constraints
	if _, err := DB.Exec(`CREATE EXTENSION IF NOT EXISTS btree_gist;`); err != nil {
		return err
	}
	// Create table if not exists
	if _, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS duty_assignments (
			id SERIAL PRIMARY KEY,
			employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
			client_id INT REFERENCES clients(id) ON DELETE SET NULL,
			agenda TEXT NOT NULL,
			start_date DATE NOT NULL,
			end_date DATE NOT NULL,
			is_unavailable BOOLEAN NOT NULL DEFAULT FALSE,
			CHECK (end_date >= start_date)
		);
	`); err != nil {
		return err
	}
	// Add exclusion constraint to prevent overlaps per employee
	if _, err := DB.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'no_overlap_per_employee'
			) THEN
				ALTER TABLE duty_assignments
					ADD CONSTRAINT no_overlap_per_employee EXCLUDE USING gist (
						employee_id WITH =,
						daterange(start_date, end_date, '[]') WITH &&
					);
			END IF;
		END $$;
	`); err != nil {
		return err
	}
	// Helpful index
	if _, err := DB.Exec(`CREATE INDEX IF NOT EXISTS idx_duty_assignments_employee_date ON duty_assignments (employee_id, start_date, end_date);`); err != nil {
		return err
	}
	return nil
}

// ensurePgTrgm enables trigram extension for fuzzy search
func ensurePgTrgm() error {
	if _, err := DB.Exec(`CREATE EXTENSION IF NOT EXISTS pg_trgm;`); err != nil {
		return err
	}
	// Create GIN trigram index on employees.name for faster similarity lookups
	if _, err := DB.Exec(`CREATE INDEX IF NOT EXISTS idx_employees_name_trgm ON employees USING GIN (name gin_trgm_ops);`); err != nil {
		return err
	}
	return nil
}
