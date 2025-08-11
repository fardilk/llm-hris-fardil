package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fardilk/llm-hris-fardil/db"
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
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
	list, err := db.GetDutyAssignmentsByEmployee(empID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}
