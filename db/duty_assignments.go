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
	err = DB.QueryRow(`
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

	_, err = DB.Exec(`
		INSERT INTO duty_assignments (employee_id, client_id, agenda, start_date, end_date, is_unavailable)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, empID, nullableClient, agenda, sd.Format("2006-01-02"), ed.Format("2006-01-02"), isUnavailable)
	return err
}

func GetDutyAssignmentsByEmployee(empID int) ([]models.DutyAssignment, error) {
	rows, err := DB.Query(`SELECT id, employee_id, client_id, agenda, start_date, end_date, is_unavailable FROM duty_assignments WHERE employee_id=$1 ORDER BY start_date`, empID)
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
	_, err := DB.Exec(`DELETE FROM duty_assignments WHERE id=$1`, id)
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
	// Load employees with a client mapping
	rows, err := DB.Query(`SELECT id, COALESCE(client_id, 0) FROM employees ORDER BY id`)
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
	// Available (unavailable = false) single-day records
	for i := nAssign; i < len(emps); i++ {
		e := emps[i]
		start := now.AddDate(0, 0, rand.Intn(7))
		agenda := "Available for assignment"
		if _, err := tx.Exec(ins, e.id, e.clientID, agenda, start.Format("2006-01-02"), start.Format("2006-01-02"), false); err != nil {
			return assigned, available, err
		}
		available++
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return assigned, available, nil
}
