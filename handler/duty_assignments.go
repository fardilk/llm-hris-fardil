package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/models"
)

// CreateDutyAssignmentHandler accepts JSON { employee_id, client_id?, agenda, start_date, end_date?, is_unavailable }
// is_unavailable accepts 0 or 1
func CreateDutyAssignmentHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		EmployeeID    int    `json:"employee_id"`
		ClientID      *int   `json:"client_id"`
		Agenda        string `json:"agenda"`
		StartDate     string `json:"start_date"`
		EndDate       string `json:"end_date"`
		IsUnavailable int    `json:"is_unavailable"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var clientID sql.NullInt32
	if body.ClientID != nil {
		clientID = sql.NullInt32{Int32: int32(*body.ClientID), Valid: true}
	}
	if err := db.CreateDutyAssignment(body.EmployeeID, clientID, body.Agenda, body.StartDate, body.EndDate, body.IsUnavailable); err != nil {
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{}`))
}

func GetDutyAssignmentsByEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	empIDStr := r.URL.Query().Get("employee_id")
	empID, err := strconv.Atoi(empIDStr)
	if err != nil || empID <= 0 {
		http.Error(w, "invalid employee_id", http.StatusBadRequest)
		return
	}
	includePast := r.URL.Query().Get("include_past")
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")

	var list []models.DutyAssignment
	var err2 error
	// If include_past=1, return full history
	if includePast == "1" {
		listRaw, err := db.GetDutyAssignmentsByEmployee(empID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		list = listRaw
		err2 = nil
	} else if start != "" {
		if end == "" {
			end = start
		}
		list2, err := db.GetDutyAssignmentsByEmployeeInWindow(empID, start, end)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		list = list2
		err2 = nil
	} else {
		// default: only current or future assignments — end_date >= today
		today := time.Now().UTC().Format("2006-01-02")
		farFuture := "9999-12-31"
		list2, err := db.GetDutyAssignmentsByEmployeeInWindow(empID, today, farFuture)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		list = list2
		err2 = nil
	}
	if err2 != nil {
		http.Error(w, err2.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Total-Count", strconv.Itoa(len(list)))
	json.NewEncoder(w).Encode(list)
}

func DeleteDutyAssignmentHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := db.DeleteDutyAssignment(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}

// Availability: who is free in a given date range (no overlaps of unavailable=true)
func GetAvailabilityHandler(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")
	deptStr := r.URL.Query().Get("department_id")
	posStr := r.URL.Query().Get("position_id")
	showAssignments := r.URL.Query().Get("show_assignments")
	// If no start_date provided, return employees that have no assignments (global available)
	if start == "" {
		emps, err := db.GetEmployeesWithoutAssignments()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Total-Count", strconv.Itoa(len(emps)))
		json.NewEncoder(w).Encode(emps)
		return
	}
	if end == "" {
		end = start
	}
	var dept, pos int
	if deptStr != "" {
		dept, _ = strconv.Atoi(deptStr)
	}
	if posStr != "" {
		pos, _ = strconv.Atoi(posStr)
	}
	var list []interface{}
	var err error
	if dept > 0 && pos > 0 {
		emps, e := db.GetAvailableEmployees(start, end, dept, pos)
		listInterface := make([]interface{}, len(emps))
		for i, v := range emps {
			listInterface[i] = v
		}
		list, err = listInterface, e
	} else if dept > 0 {
		emps, e := db.GetAvailableEmployees(start, end, dept)
		listInterface := make([]interface{}, len(emps))
		for i, v := range emps {
			listInterface[i] = v
		}
		list, err = listInterface, e
	} else if pos > 0 {
		emps, e := db.GetAvailableEmployees(start, end, 0, pos)
		listInterface := make([]interface{}, len(emps))
		for i, v := range emps {
			listInterface[i] = v
		}
		list, err = listInterface, e
	} else {
		emps, e := db.GetAvailableEmployees(start, end)
		listInterface := make([]interface{}, len(emps))
		for i, v := range emps {
			listInterface[i] = v
		}
		list, err = listInterface, e
	}
	// If caller requested the overlapping assignment rows instead of available employees
	if showAssignments == "1" {
		// return duty assignments overlapping the window
		das, derr := db.GetDutyAssignmentsInWindow(start, end)
		if derr != nil {
			http.Error(w, derr.Error(), http.StatusInternalServerError)
			return
		}
		// convert to interface slice
		list = make([]interface{}, len(das))
		for i := range das {
			list[i] = das[i]
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Total-Count", strconv.Itoa(len(list)))
	json.NewEncoder(w).Encode(list)
}

// Client visits: counts for a client in a date window
func GetClientVisitsHandler(w http.ResponseWriter, r *http.Request) {
	clientIDStr := r.URL.Query().Get("client_id")
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")
	if clientIDStr == "" || start == "" {
		http.Error(w, "client_id and start_date required", http.StatusBadRequest)
		return
	}
	if end == "" {
		end = start
	}
	clientID, _ := strconv.Atoi(clientIDStr)
	total, unique, err := db.GetClientVisitStats(clientID, start, end)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"total_assignments": total, "unique_employees": unique, "start_date": start, "end_date": end})
}

// AvailabilitySummary returns counts using the project's authoritative definitions:
// - total_assignments: number of distinct employees that have at least one assignment (on-duty)
// - available: employees without any assignment
// - unavailable: same as total_assignments (employees set on-duty)
// - unassigned: same as available
func GetAvailabilitySummaryHandler(w http.ResponseWriter, r *http.Request) {
	// support optional start_date/end_date to compute dashboard counts for a date range
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")
	var totalAssign, avail int
	var err error
	if start != "" {
		if end == "" {
			end = start
		}
		totalAssign, err = db.CountEmployeesWithAssignmentsInRange(start, end)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		avail, err = db.CountEmployeesWithoutAssignmentsInRange(start, end)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		totalAssign, err = db.CountEmployeesWithAssignments()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		avail, err = db.CountEmployeesWithoutAssignments()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	// per your definitions
	unavailable := totalAssign
	unassigned := avail

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_assignments": totalAssign,
		"available":         avail,
		"unavailable":       unavailable,
		"unassigned":        unassigned,
		"start_date":        start,
		"end_date":          end,
	})
}
