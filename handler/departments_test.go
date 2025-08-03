package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"strconv"

	"github.com/fardilk/llm-hris-fardil/models"
)

func TestCreateDepartmentHandler(t *testing.T) {
	dept := models.Department{
		Name: "Test Dept",
	}
	body, _ := json.Marshal(dept)
	req := httptest.NewRequest(http.MethodPost, "/api/departments", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateDepartmentHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllDepartmentsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/departments", nil)
	w := httptest.NewRecorder()
	GetAllDepartmentsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetDepartmentHandler(t *testing.T) {
	// Assume ID 1 exists
	req := httptest.NewRequest(http.MethodGet, "/api/departments?id=1", nil)
	w := httptest.NewRecorder()
	GetDepartmentHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateDepartmentHandler(t *testing.T) {
	dept := models.Department{
		ID:   1,
		Name: "Updated Dept",
	}
	body, _ := json.Marshal(dept)
	req := httptest.NewRequest(http.MethodPut, "/api/departments", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdateDepartmentHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeleteDepartmentHandler(t *testing.T) {
	// Ensure department exists before deleting
	dept := models.Department{
		Name: "Delete Dept",
	}
	body, _ := json.Marshal(dept)
	req := httptest.NewRequest(http.MethodPost, "/api/departments", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateDepartmentHandler(w, req)

	// Get the last inserted department's ID (assume it's the max ID)
	reqGet := httptest.NewRequest(http.MethodGet, "/api/departments", nil)
	wGet := httptest.NewRecorder()
	GetAllDepartmentsHandler(wGet, reqGet)
	var depts []models.Department
	json.Unmarshal(wGet.Body.Bytes(), &depts)
	var lastID int
	for _, d := range depts {
		if d.Name == "Delete Dept" {
			lastID = d.ID
		}
	}

	// Now delete
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/departments?id="+strconv.Itoa(lastID), nil)
	wDel := httptest.NewRecorder()
	DeleteDepartmentHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
