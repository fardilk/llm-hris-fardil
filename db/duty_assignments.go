package db

import (
	"database/sql"
	"errors"
	"math/rand"
	"strings"
	"time"

	"github.com/fardilk/llm-hris-fardil/models"
)

// CreateDutyAssignment creates a new duty assignment with validations.
// If endDate is empty, defaults to startDate (1 day assignment).
// isUnavailableInt accepts 0/1 and is mapped to boolean.
func CreateDutyAssignment(empID int, clientID sql.NullInt32, agenda string, startDate, endDate string, isUnavailableInt int) error {
	if agenda == "" {
		return errors.New("agenda is required")
	}
	if startDate == "" {
		return errors.New("start_date is required")
	}
	if isUnavailableInt != 0 && isUnavailableInt != 1 {
		return errors.New("is_unavailable must be 0 or 1")
	}
	// Parse dates
	sd, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return errors.New("invalid start_date format, expected YYYY-MM-DD")
	}
	var ed time.Time
	if strings.TrimSpace(endDate) == "" {
		ed = sd // default 1 day
	} else {
		ed, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return errors.New("invalid end_date format, expected YYYY-MM-DD")
		}
	}
	if ed.Before(sd) {
		return errors.New("end_date must be >= start_date")
	}

	// Check overlaps per employee
	var exists bool
	err = QueryRowWithLog(`
		SELECT EXISTS (
			SELECT 1 FROM duty_assignments
			WHERE employee_id = $1
			AND daterange(start_date, end_date, '[]') && daterange($2::date, $3::date, '[]')
		)`, empID, sd.Format("2006-01-02"), ed.Format("2006-01-02")).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("overlapping assignment exists for this employee")
	}

	isUnavailable := isUnavailableInt == 1
	var nullableClient interface{}
	if clientID.Valid {
		nullableClient = clientID.Int32
	} else {
		nullableClient = nil
	}

	_, err = ExecWithLog(`
		INSERT INTO duty_assignments (employee_id, client_id, agenda, start_date, end_date, is_unavailable)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, empID, nullableClient, agenda, sd.Format("2006-01-02"), ed.Format("2006-01-02"), isUnavailable)
	return err
}

func GetDutyAssignmentsByEmployee(empID int) ([]models.DutyAssignment, error) {
	rows, err := QueryWithLog(`SELECT id, employee_id, client_id, agenda, start_date, end_date, is_unavailable FROM duty_assignments WHERE employee_id=$1 ORDER BY start_date`, empID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.DutyAssignment
	for rows.Next() {
		var da models.DutyAssignment
		var clientID sql.NullInt64
		var isUnavailable bool
		if err := rows.Scan(&da.ID, &da.EmployeeID, &clientID, &da.Agenda, &da.StartDate, &da.EndDate, &isUnavailable); err != nil {
			return nil, err
		}
		if clientID.Valid {
			v := int(clientID.Int64)
			da.ClientID = &v
		}
		da.IsUnavailable = isUnavailable
		list = append(list, da)
	}
	return list, nil
}

// GetDutyAssignmentsByEmployeeInWindow returns assignments for an employee overlapping the inclusive date window
func GetDutyAssignmentsByEmployeeInWindow(empID int, startDate, endDate string) ([]models.DutyAssignment, error) {
	if strings.TrimSpace(startDate) == "" {
		return GetDutyAssignmentsByEmployee(empID)
	}
	if strings.TrimSpace(endDate) == "" {
		endDate = startDate
	}
	rows, err := QueryWithLog(`
		SELECT id, employee_id, client_id, agenda, start_date, end_date, is_unavailable
		FROM duty_assignments
		WHERE employee_id=$1
		AND daterange(start_date, end_date, '[]') && daterange($2::date, $3::date, '[]')
		ORDER BY start_date
	`, empID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.DutyAssignment
	for rows.Next() {
		var da models.DutyAssignment
		var clientID sql.NullInt64
		var isUnavailable bool
		if err := rows.Scan(&da.ID, &da.EmployeeID, &clientID, &da.Agenda, &da.StartDate, &da.EndDate, &isUnavailable); err != nil {
			return nil, err
		}
		if clientID.Valid {
			v := int(clientID.Int64)
			da.ClientID = &v
		}
		da.IsUnavailable = isUnavailable
		list = append(list, da)
	}
	return list, nil
}

func DeleteDutyAssignment(id int) error {
	_, err := ExecWithLog(`DELETE FROM duty_assignments WHERE id=$1`, id)
	return err
}

// SeedDutyAssignmentsRandom seeds random duty assignments.
// ratio determines fraction of employees to mark unavailable (assigned).
// Returns counts of created assigned and available records.
func SeedDutyAssignmentsRandom(ratio float64) (int, int, error) {
	// Ensure table exists
	if err := EnsureDutyAssignments(); err != nil {
		return 0, 0, err
	}
	// Clear existing seeded data to avoid overlap constraint failures when reseeding
	if _, err := ExecWithLog(`TRUNCATE TABLE duty_assignments RESTART IDENTITY`); err != nil {
		return 0, 0, err
	}
	// Load employees with a client mapping
	rows, err := QueryWithLog(`SELECT id, COALESCE(client_id, 0) FROM employees ORDER BY id`)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	type emp struct {
		id       int
		clientID int
	}
	var emps []emp
	for rows.Next() {
		var e emp
		if err := rows.Scan(&e.id, &e.clientID); err != nil {
			return 0, 0, err
		}
		// If no client_id, skip (we rely on employee's client)
		if e.clientID == 0 {
			continue
		}
		emps = append(emps, e)
	}
	if len(emps) == 0 {
		return 0, 0, errors.New("no employees with client_id found to seed")
	}

	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(emps), func(i, j int) { emps[i], emps[j] = emps[j], emps[i] })
	nAssign := int(float64(len(emps)) * ratio)
	if nAssign < 0 {
		nAssign = 0
	}
	if nAssign > len(emps) {
		nAssign = len(emps)
	}

	agendas := []string{
		"Implementasi modul HRIS",
		"Pelatihan internal",
		"Audit proses",
		"Koordinasi vendor",
		"Rollout aplikasi",
		"Analisis kebutuhan",
		"Migrasi sistem",
		"Dukungan operasional",
		"Workshop tim",
		"Onboarding karyawan",
	}

	now := time.Now().UTC()
	assigned, available := 0, 0
	tx, err := DB.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	ins := `INSERT INTO duty_assignments (employee_id, client_id, agenda, start_date, end_date, is_unavailable)
			VALUES ($1, $2, $3, $4, $5, $6)`

	// Assigned (unavailable = true)
	for i := 0; i < nAssign; i++ {
		e := emps[i]
		start := now.AddDate(0, 0, rand.Intn(7))
		dur := rand.Intn(3) + 1 // 1-3 days
		end := start.AddDate(0, 0, dur-1)
		agenda := agendas[rand.Intn(len(agendas))]
		if _, err := tx.Exec(ins, e.id, e.clientID, agenda, start.Format("2006-01-02"), end.Format("2006-01-02"), true); err != nil {
			return assigned, available, err
		}
		assigned++
	}
	// Remaining employees are considered available (no rows needed)
	available = len(emps) - assigned

	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return assigned, available, nil
}

// GetAvailableEmployees returns employees who are free for the inclusive date range (no overlaps with unavailable=true)
func GetAvailableEmployees(startDate, endDate string, filters ...int) ([]models.Employee, error) {
	// Backward compatible wrapper: if called with 2 args, use previous behavior
	var deptID, posID *int
	if len(filters) > 0 {
		deptID = &filters[0]
	}
	if len(filters) > 1 {
		posID = &filters[1]
	}
	_, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, expected YYYY-MM-DD")
	}
	if strings.TrimSpace(endDate) == "" {
		endDate = startDate
	}
	_, err = time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, errors.New("invalid end_date format, expected YYYY-MM-DD")
	}

	query := `
		SELECT e.id, e.name, e.age, e.department_id, e.position_id, e.client_id
		FROM employees e
		WHERE NOT EXISTS (
			SELECT 1 FROM duty_assignments da
			WHERE da.employee_id = e.id
			AND da.is_unavailable = TRUE
			AND daterange(da.start_date, da.end_date, '[]') && daterange($1::date, $2::date, '[]')
		)`
	args := []interface{}{startDate, endDate}
	if deptID != nil && *deptID > 0 {
		query += " AND e.department_id = $3"
		args = append(args, *deptID)
	}
	if posID != nil && *posID > 0 {
		if len(args) == 3 {
			query += " AND e.position_id = $4"
		} else {
			query += " AND e.position_id = $3"
		}
		args = append(args, *posID)
	}
	query += " ORDER BY e.id"

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.DepartmentID, &e.PositionID, &e.ClientID); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

// GetClientVisitStats returns total assignments and unique employees for a client within a date range
func GetClientVisitStats(clientID int, startDate, endDate string) (int, int, error) {
	_, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return 0, 0, errors.New("invalid start_date format, expected YYYY-MM-DD")
	}
	if strings.TrimSpace(endDate) == "" {
		endDate = startDate
	}
	_, err = time.Parse("2006-01-02", endDate)
	if err != nil {
		return 0, 0, errors.New("invalid end_date format, expected YYYY-MM-DD")
	}
	var total, unique int
	err = DB.QueryRow(`
		SELECT COUNT(*) AS total, COUNT(DISTINCT employee_id) AS unique
		FROM duty_assignments
		WHERE is_unavailable = TRUE AND client_id = $1
		AND daterange(start_date, end_date, '[]') && daterange($2::date, $3::date, '[]')
	`, clientID, startDate, endDate).Scan(&total, &unique)
	if err != nil {
		return 0, 0, err
	}
	return total, unique, nil
}

// GetDutyAssignmentsInWindow returns all duty assignments that overlap the inclusive date window
func GetDutyAssignmentsInWindow(startDate, endDate string) ([]models.DutyAssignment, error) {
	if strings.TrimSpace(startDate) == "" {
		return nil, errors.New("start_date is required")
	}
	if strings.TrimSpace(endDate) == "" {
		endDate = startDate
	}
	// validate dates
	if _, err := time.Parse("2006-01-02", startDate); err != nil {
		return nil, errors.New("invalid start_date format, expected YYYY-MM-DD")
	}
	if _, err := time.Parse("2006-01-02", endDate); err != nil {
		return nil, errors.New("invalid end_date format, expected YYYY-MM-DD")
	}

	rows, err := QueryWithLog(`
		SELECT id, employee_id, client_id, agenda, start_date, end_date, is_unavailable
		FROM duty_assignments
		WHERE daterange(start_date, end_date, '[]') && daterange($1::date, $2::date, '[]')
		ORDER BY start_date
	`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.DutyAssignment
	for rows.Next() {
		var da models.DutyAssignment
		var clientID sql.NullInt64
		var isUnavailable bool
		if err := rows.Scan(&da.ID, &da.EmployeeID, &clientID, &da.Agenda, &da.StartDate, &da.EndDate, &isUnavailable); err != nil {
			return nil, err
		}
		if clientID.Valid {
			v := int(clientID.Int64)
			da.ClientID = &v
		}
		da.IsUnavailable = isUnavailable
		list = append(list, da)
	}
	return list, nil
}
