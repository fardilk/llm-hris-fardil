package db

import (
	"fmt"

	"github.com/fardilk/llm-hris-fardil/models"
)

// GetEmployeesWithAssignments returns employees that have at least one duty_assignment record
func GetEmployeesWithAssignments() ([]models.Employee, error) {
	rows, err := QueryWithLog(`
        SELECT DISTINCT e.id, e.name, e.age, e.department_id, e.position_id, e.client_id
        FROM employees e
        JOIN duty_assignments da ON da.employee_id = e.id
        ORDER BY e.name
    `)
	if err != nil {
		return nil, fmt.Errorf("GetEmployeesWithAssignments query: %w", err)
	}
	defer rows.Close()
	var out []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.DepartmentID, &e.PositionID, &e.ClientID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// GetEmployeesWithoutAssignments returns employees that have no duty_assignment records
func GetEmployeesWithoutAssignments() ([]models.Employee, error) {
	rows, err := QueryWithLog(`
        SELECT e.id, e.name, e.age, e.department_id, e.position_id, e.client_id
        FROM employees e
        WHERE NOT EXISTS (SELECT 1 FROM duty_assignments da WHERE da.employee_id = e.id)
        ORDER BY e.name
    `)
	if err != nil {
		return nil, fmt.Errorf("GetEmployeesWithoutAssignments query: %w", err)
	}
	defer rows.Close()
	var out []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.DepartmentID, &e.PositionID, &e.ClientID); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// CountEmployeesWithAssignments returns the number of distinct employees that have at least one assignment
func CountEmployeesWithAssignments() (int, error) {
	var n int
	row := QueryRowWithLog(`SELECT COUNT(DISTINCT employee_id) FROM duty_assignments WHERE is_unavailable = TRUE`)
	if err := row.Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// CountEmployeesWithoutAssignments returns count of employees with no assignments
func CountEmployeesWithoutAssignments() (int, error) {
	var total, withAssign int
	if err := QueryRowWithLog(`SELECT COUNT(1) FROM employees`).Scan(&total); err != nil {
		return 0, err
	}
	if err := QueryRowWithLog(`SELECT COUNT(DISTINCT employee_id) FROM duty_assignments WHERE is_unavailable = TRUE`).Scan(&withAssign); err != nil {
		return 0, err
	}
	return total - withAssign, nil
}

// CountEmployeesWithAssignmentsInRange returns number of distinct employees with >=1 assignment overlapping the given date range
func CountEmployeesWithAssignmentsInRange(startDate, endDate string) (int, error) {
	var n int
	row := QueryRowWithLog(`
		SELECT COUNT(DISTINCT employee_id) FROM duty_assignments
		WHERE is_unavailable = TRUE
		AND daterange(start_date, end_date, '[]') && daterange($1::date, $2::date, '[]')
	`, startDate, endDate)
	if err := row.Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// CountEmployeesWithoutAssignmentsInRange returns number of employees that have no assignments overlapping the given date range
func CountEmployeesWithoutAssignmentsInRange(startDate, endDate string) (int, error) {
	var n int
	row := QueryRowWithLog(`
		SELECT COUNT(1) FROM employees e
		WHERE NOT EXISTS (
			SELECT 1 FROM duty_assignments da
			WHERE da.employee_id = e.id
			AND da.is_unavailable = TRUE
			AND daterange(da.start_date, da.end_date, '[]') && daterange($1::date, $2::date, '[]')
		)
	`, startDate, endDate)
	if err := row.Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
