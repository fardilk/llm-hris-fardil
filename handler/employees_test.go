package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"strconv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/models"
)

func TestMain(m *testing.M) {
	db.InitDB() // Initialize the DB connection
	code := m.Run()
	os.Exit(code)
}

func TestCreateEmployeeHandler(t *testing.T) {
	emp := models.Employee{
		Name:         "Test User",
		Age:          30,
		DepartmentID: 1,
		PositionID:   1,
		ClientID:     1,
	}
	body, _ := json.Marshal(emp)
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateEmployeeHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllEmployeesHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/employees", nil)
	w := httptest.NewRecorder()
	GetAllEmployeesHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetEmployeeHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/employees?id=1", nil)
	w := httptest.NewRecorder()
	GetEmployeeHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateEmployeeHandler(t *testing.T) {
	emp := models.Employee{
		ID:           1,
		Name:         "Updated User",
		Age:          31,
		DepartmentID: 2,
		PositionID:   2,
		ClientID:     2,
	}
	body, _ := json.Marshal(emp)
	req := httptest.NewRequest(http.MethodPut, "/api/employees", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdateEmployeeHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeleteEmployeeHandler(t *testing.T) {
	// Ensure employee exists before deleting
	emp := models.Employee{
		Name:         "Delete Me",
		Age:          22,
		DepartmentID: 1,
		PositionID:   1,
		ClientID:     1,
	}
	body, _ := json.Marshal(emp)
	req := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateEmployeeHandler(w, req)

	// Get the last inserted employee's ID (assume it's the max ID)
	reqGet := httptest.NewRequest(http.MethodGet, "/api/employees", nil)
	wGet := httptest.NewRecorder()
	GetAllEmployeesHandler(wGet, reqGet)
	var emps []models.Employee
	json.Unmarshal(wGet.Body.Bytes(), &emps)
	var lastID int
	for _, e := range emps {
		if e.Name == "Delete Me" {
			lastID = e.ID
		}
	}

	// Now delete
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/employees?id="+strconv.Itoa(lastID), nil)
	wDel := httptest.NewRecorder()
	DeleteEmployeeHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
