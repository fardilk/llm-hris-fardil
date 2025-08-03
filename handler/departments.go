package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/models"
)

// CreateDepartmentHandler handles POST /api/departments
func CreateDepartmentHandler(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.CreateDepartment(dept); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dept)
}

// GetAllDepartmentsHandler handles GET /api/departments
func GetAllDepartmentsHandler(w http.ResponseWriter, r *http.Request) {
	depts, err := db.GetAllDepartments()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(depts)
}

// GetDepartmentHandler handles GET /api/departments?id=1
func GetDepartmentHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	dept, err := db.GetDepartmentByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dept)
}

// UpdateDepartmentHandler handles PUT /api/departments
func UpdateDepartmentHandler(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.UpdateDepartment(dept); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dept)
}

// DeleteDepartmentHandler handles DELETE /api/departments?id=1
func DeleteDepartmentHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.DeleteDepartment(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("deleted"))
}
