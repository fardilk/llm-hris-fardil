package models

type DutyAssignment struct {
	ID            int    `json:"id"`
	EmployeeID    int    `json:"employee_id"`
	ClientID      *int   `json:"client_id,omitempty"`
	Agenda        string `json:"agenda"`
	StartDate     string `json:"start_date"` // YYYY-MM-DD
	EndDate       string `json:"end_date"`   // YYYY-MM-DD
	IsUnavailable bool   `json:"is_unavailable"`
}
