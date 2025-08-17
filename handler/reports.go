package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/fardilk/llm-hris-fardil/db"
)

// GetEmployeesPerClientReport returns {client: {count: N, employees: [..]}, ...}
func GetEmployeesPerClientReport(w http.ResponseWriter, r *http.Request) {
	m, err := db.EmployeesPerClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	type item struct {
		Count     int      `json:"count"`
		Employees []string `json:"employees"`
	}
	out := map[string]item{}
	for k, v := range m {
		out[k] = item{Count: len(v), Employees: v}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// GetUnavailableEmployees returns names who have an unavailable=true assignment overlapping a date window
// Query: /api/reports/unavailable?start=YYYY-MM-DD&end=YYYY-MM-DD
func GetUnavailableEmployees(w http.ResponseWriter, r *http.Request) {
	// support both start/end and start_date/end_date query names
	start := r.URL.Query().Get("start")
	if start == "" {
		start = r.URL.Query().Get("start_date")
	}
	end := r.URL.Query().Get("end")
	if end == "" {
		end = r.URL.Query().Get("end_date")
	}

	w.Header().Set("Content-Type", "application/json")
	if start == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "start is required (YYYY-MM-DD)"})
		return
	}
	if end == "" {
		end = start
	}
	list, err := db.GetDutyAssignmentsInWindow(start, end)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	type UnavailableItem struct {
		EmployeeID int    `json:"employee_id"`
		Name       string `json:"name"`
		Agenda     string `json:"agenda"`
		StartDate  string `json:"start_date"`
		EndDate    string `json:"end_date"`
		Client     string `json:"client"`
	}

	seen := map[int]bool{}
	out := []UnavailableItem{}
	for _, da := range list {
		if !da.IsUnavailable {
			continue
		}
		if seen[da.EmployeeID] {
			continue
		}
		emp, e := db.GetEmployeeByID(da.EmployeeID)
		if e != nil || emp.ID == 0 {
			continue
		}
		clientName := ""
		if da.ClientID != nil {
			if c, ce := db.GetClientByID(*da.ClientID); ce == nil && c.ID > 0 {
				clientName = c.Name
			}
		}
		// normalize date strings to YYYY-MM-DD
		norm := func(s string) string {
			if s == "" {
				return s
			}
			if t, err := time.Parse("2006-01-02", s); err == nil {
				return t.Format("2006-01-02")
			}
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				return t.Format("2006-01-02")
			}
			return s
		}
		out = append(out, UnavailableItem{
			EmployeeID: emp.ID,
			Name:       emp.Name,
			Agenda:     da.Agenda,
			StartDate:  norm(da.StartDate),
			EndDate:    norm(da.EndDate),
			Client:     clientName,
		})
		seen[da.EmployeeID] = true
	}

	_ = json.NewEncoder(w).Encode(out)
}

// GetReavailability returns next available date for an employee name (end_date+1 if currently/next assignment exists)
// Query: /api/reports/reavailability?name=<emp name>
func GetReavailability(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	emp, err := db.GetEmployeeByName(name)
	if err != nil || emp.ID == 0 {
		if cand, sim, ferr := db.FindEmployeeByNameFuzzy(name); ferr == nil && sim >= 0.6 && cand.ID > 0 {
			emp = cand
		} else {
			http.Error(w, "employee not found", http.StatusNotFound)
			return
		}
	}
	list, err := db.GetDutyAssignmentsByEmployee(emp.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	avail := time.Now().UTC().Format("2006-01-02")
	// consider only assignments marked as unavailable, take the max end_date
	var maxEnd string
	for _, da := range list {
		if da.IsUnavailable {
			if maxEnd == "" || da.EndDate > maxEnd {
				maxEnd = da.EndDate
			}
		}
	}
	if maxEnd != "" {
		if t, e := time.Parse("2006-01-02", maxEnd); e == nil {
			t = t.AddDate(0, 0, 1)
			avail = t.Format("2006-01-02")
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"employee":       emp.Name,
		"available_from": avail,
	})
}
