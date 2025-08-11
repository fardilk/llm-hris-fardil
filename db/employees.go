package db

import "github.com/fardilk/llm-hris-fardil/models"

// SeedClients seeds the clients table with 5 clients
func SeedClients() error {
	_, err := DB.Exec(`TRUNCATE TABLE clients RESTART IDENTITY CASCADE;
		INSERT INTO clients (name) VALUES
		('PT Nusantara'),
		('PT Garuda'),
		('PT Satu Data'),
		('PT Mandiri'),
		('PT Telkom');
	`)
	return err
}

// SeedDepartments seeds the departments table with 5 departments
func SeedDepartments() error {
	_, err := DB.Exec(`TRUNCATE TABLE departments RESTART IDENTITY CASCADE;
		INSERT INTO departments (name) VALUES
		('HR'),
		('Finance'),
		('IT'),
		('Marketing'),
		('Operations');
	`)
	return err
}

// SeedPositions seeds the positions table with 5 positions
func SeedPositions() error {
	_, err := DB.Exec(`TRUNCATE TABLE positions RESTART IDENTITY CASCADE;
		INSERT INTO positions (name) VALUES
		('Manager'),
		('Staff'),
		('Supervisor'),
		('Analyst'),
		('Director');
	`)
	return err
}

// SeedEmployees seeds the employees table with 100 Indonesian employees
func SeedEmployees() error {
	_, err := DB.Exec(`TRUNCATE TABLE employees RESTART IDENTITY CASCADE;
			   INSERT INTO employees (name, age, department_id, position_id, client_id) VALUES
			   ('Fardil Khalidi', 30, 1, 1, 1),
			   ('Puja Altiar', 28, 2, 2, 2),
			   ('Rana Lubis', 32, 3, 3, 3),
			   ('Aril Haromi', 29, 4, 4, 4),
			   ('Kenny Faras', 31, 5, 5, 5),
			   ('Budi Santoso', 30, 1, 2, 2),
			   ('Nina Kartika', 27, 2, 3, 3),
			   ('Dimas Saputra', 33, 3, 4, 4),
			   ('Vina Oktaviani', 26, 4, 5, 5),
			   ('Rama Aditya', 30, 5, 1, 1)
	   `)
	return err
}

// CreateEmployee inserts a new employee into the database
func CreateEmployee(emp models.Employee) error {
	_, err := DB.Exec(`INSERT INTO employees (name, age, department_id, position_id, client_id) VALUES ($1, $2, $3, $4, $5)`,
		emp.Name, emp.Age, emp.DepartmentID, emp.PositionID, emp.ClientID)
	return err
}

// GetEmployeeByID retrieves an employee by ID
func GetEmployeeByID(id int) (models.Employee, error) {
	var emp models.Employee
	err := DB.QueryRow(`SELECT id, name, age, department_id, position_id, client_id FROM employees WHERE id = $1`, id).
		Scan(&emp.ID, &emp.Name, &emp.Age, &emp.DepartmentID, &emp.PositionID, &emp.ClientID)
	return emp, err
}

// UpdateEmployee updates an employee's details
func UpdateEmployee(emp models.Employee) error {
	_, err := DB.Exec(`UPDATE employees SET name = $1, age = $2, department_id = $3, position_id = $4, client_id = $5 WHERE id = $6`,
		emp.Name, emp.Age, emp.DepartmentID, emp.PositionID, emp.ClientID, emp.ID)
	return err
}

// DeleteEmployee deletes an employee by ID
func DeleteEmployee(id int) error {
	_, err := DB.Exec("DELETE FROM employees WHERE id = $1", id)
	return err
}

// GetAllEmployees returns all employees from the database
func GetAllEmployees() ([]models.Employee, error) {
	rows, err := DB.Query("SELECT id, name, age, department_id, position_id, client_id FROM employees")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		err := rows.Scan(&emp.ID, &emp.Name, &emp.Age, &emp.DepartmentID, &emp.PositionID, &emp.ClientID)
		if err != nil {
			return nil, err
		}
		employees = append(employees, emp)
	}
	return employees, nil
}

// SeedAll seeds all related tables in order
func SeedAll() error {
	if err := SeedClients(); err != nil {
		return err
	}
	if err := SeedDepartments(); err != nil {
		return err
	}
	if err := SeedPositions(); err != nil {
		return err
	}
	if err := SeedEmployees(); err != nil {
		return err
	}
	return nil
}

// NormalizeEmployeeNames cleans up existing employee names that accidentally include
// trailing phrases like "sebagai ...", "di departemen ...", or "untuk klien ...".
// This uses PostgreSQL regex to strip those suffixes case-insensitively.
func NormalizeEmployeeNames() error {
	_, err := DB.Exec(`
		UPDATE employees
		SET name = trim(
			BOTH ' '
			FROM regexp_replace(
				regexp_replace(
					regexp_replace(name,
						'(?i)\\s+sebagai.*$',
						'',
						'g'
					),
					'(?i)\\s+di\\s+departemen.*$',
					'',
					'g'
				),
				'(?i)\\s+untuk\\s+(klien|client).*$',
				'',
				'g'
			)
		);
	`)
	return err
}
