package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/fardilk/llm-hris-fardil/models"
)

func TestCreateEmployeeProjectHandler(t *testing.T) {
	// Ensure client, employee, and project exist
	client := models.Client{
		Name: "Test EP Client",
	}
	clientBody, _ := json.Marshal(client)
	clientReq := httptest.NewRequest(http.MethodPost, "/api/clients", bytes.NewReader(clientBody))
	clientW := httptest.NewRecorder()
	CreateClientHandler(clientW, clientReq)

	// Get created client ID
	clientListReq := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
	clientListW := httptest.NewRecorder()
	GetAllClientsHandler(clientListW, clientListReq)
	var clients []models.Client
	json.Unmarshal(clientListW.Body.Bytes(), &clients)
	var clientID int
	for _, c := range clients {
		if c.Name == "Test EP Client" {
			clientID = c.ID
		}
	}

	emp := models.Employee{
		Name:         "Test EP User",
		Age:          30,
		DepartmentID: 1,
		PositionID:   1,
		ClientID:     clientID,
	}
	empBody, _ := json.Marshal(emp)
	empReq := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewReader(empBody))
	empW := httptest.NewRecorder()
	CreateEmployeeHandler(empW, empReq)

	proj := models.Project{
		Name:     "Test EP Project",
		ClientID: clientID,
	}
	projBody, _ := json.Marshal(proj)
	projReq := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(projBody))
	projW := httptest.NewRecorder()
	CreateProjectHandler(projW, projReq)

	// Get created employee and project IDs
	empListReq := httptest.NewRequest(http.MethodGet, "/api/employees", nil)
	empListW := httptest.NewRecorder()
	GetAllEmployeesHandler(empListW, empListReq)
	var emps []models.Employee
	json.Unmarshal(empListW.Body.Bytes(), &emps)
	var empID int
	for _, e := range emps {
		if e.Name == "Test EP User" {
			empID = e.ID
		}
	}

	projListReq := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	projListW := httptest.NewRecorder()
	GetAllProjectsHandler(projListW, projListReq)
	var projs []models.Project
	json.Unmarshal(projListW.Body.Bytes(), &projs)
	var projID int
	for _, p := range projs {
		if p.Name == "Test EP Project" {
			projID = p.ID
		}
	}

	ep := models.EmployeeProject{
		EmployeeID: empID,
		ProjectID:  projID,
	}
	body, _ := json.Marshal(ep)
	req := httptest.NewRequest(http.MethodPost, "/api/employee_projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateEmployeeProjectHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllEmployeeProjectsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/employee_projects", nil)
	w := httptest.NewRecorder()
	GetAllEmployeeProjectsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetEmployeeProjectHandler(t *testing.T) {
	// Create client
	client := models.Client{
		Name: "Get EP Client",
	}
	clientBody, _ := json.Marshal(client)
	clientReq := httptest.NewRequest(http.MethodPost, "/api/clients", bytes.NewReader(clientBody))
	clientW := httptest.NewRecorder()
	CreateClientHandler(clientW, clientReq)

	clientListReq := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
	clientListW := httptest.NewRecorder()
	GetAllClientsHandler(clientListW, clientListReq)
	var clients []models.Client
	json.Unmarshal(clientListW.Body.Bytes(), &clients)
	var clientID int
	for _, c := range clients {
		if c.Name == "Get EP Client" {
			clientID = c.ID
		}
	}

	// Create employee
	emp := models.Employee{
		Name:         "Get EP User",
		Age:          30,
		DepartmentID: 1,
		PositionID:   1,
		ClientID:     clientID,
	}
	empBody, _ := json.Marshal(emp)
	empReq := httptest.NewRequest(http.MethodPost, "/api/employees", bytes.NewReader(empBody))
	empW := httptest.NewRecorder()
	CreateEmployeeHandler(empW, empReq)

	empListReq := httptest.NewRequest(http.MethodGet, "/api/employees", nil)
	empListW := httptest.NewRecorder()
	GetAllEmployeesHandler(empListW, empListReq)
	var emps []models.Employee
	json.Unmarshal(empListW.Body.Bytes(), &emps)
	var empID int
	for _, e := range emps {
		if e.Name == "Get EP User" {
			empID = e.ID
		}
	}

	// Create project
	proj := models.Project{
		Name:     "Get EP Project",
		ClientID: clientID,
	}
	projBody, _ := json.Marshal(proj)
	projReq := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(projBody))
	projW := httptest.NewRecorder()
	CreateProjectHandler(projW, projReq)

	projListReq := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	projListW := httptest.NewRecorder()
	GetAllProjectsHandler(projListW, projListReq)
	var projs []models.Project
	json.Unmarshal(projListW.Body.Bytes(), &projs)
	var projID int
	for _, p := range projs {
		if p.Name == "Get EP Project" {
			projID = p.ID
		}
	}

	// Create employee_project
	ep := models.EmployeeProject{
		EmployeeID: empID,
		ProjectID:  projID,
	}
	body, _ := json.Marshal(ep)
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/employee_projects", bytes.NewReader(body))
	wCreate := httptest.NewRecorder()
	CreateEmployeeProjectHandler(wCreate, reqCreate)

	// Now GET the employee_project
	req := httptest.NewRequest(http.MethodGet, "/api/employee_projects?employee_id="+strconv.Itoa(empID)+"&project_id="+strconv.Itoa(projID), nil)
	w := httptest.NewRecorder()
	GetEmployeeProjectHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateEmployeeProjectHandler(t *testing.T) {
	// Update project assignment for EmployeeID 1 from ProjectID 1 to ProjectID 2
	reqBody := struct {
		EmployeeID   int `json:"employee_id"`
		OldProjectID int `json:"old_project_id"`
		NewProjectID int `json:"new_project_id"`
	}{
		EmployeeID:   1,
		OldProjectID: 1,
		NewProjectID: 2,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/employee_projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdateEmployeeProjectHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeleteEmployeeProjectHandler(t *testing.T) {
	ep := models.EmployeeProject{
		EmployeeID: 1,
		ProjectID:  1,
	}
	body, _ := json.Marshal(ep)
	req := httptest.NewRequest(http.MethodPost, "/api/employee_projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateEmployeeProjectHandler(w, req)

	// Delete using composite key
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/employee_projects?employee_id=1&project_id=1", nil)
	wDel := httptest.NewRecorder()
	DeleteEmployeeProjectHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
