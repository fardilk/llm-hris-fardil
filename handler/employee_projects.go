package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/models"
)

func CreateEmployeeProjectHandler(w http.ResponseWriter, r *http.Request) {
	var ep models.EmployeeProject
	if err := json.NewDecoder(r.Body).Decode(&ep); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.CreateEmployeeProject(ep); err != nil {
		fmt.Println("CreateEmployeeProject DB error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ep)
}

func GetAllEmployeeProjectsHandler(w http.ResponseWriter, r *http.Request) {
	eps, err := db.GetAllEmployeeProjects()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(eps)
}

func GetEmployeeProjectHandler(w http.ResponseWriter, r *http.Request) {
	employeeIDStr := r.URL.Query().Get("employee_id")
	projectIDStr := r.URL.Query().Get("project_id")
	employeeID, err := strconv.Atoi(employeeIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	projectID, err := strconv.Atoi(projectIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ep, err := db.GetEmployeeProject(employeeID, projectID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ep)
}

func UpdateEmployeeProjectHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmployeeID   int `json:"employee_id"`
		OldProjectID int `json:"old_project_id"`
		NewProjectID int `json:"new_project_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.UpdateEmployeeProject(req.EmployeeID, req.OldProjectID, req.NewProjectID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(req)
}

func DeleteEmployeeProjectHandler(w http.ResponseWriter, r *http.Request) {
	employeeIDStr := r.URL.Query().Get("employee_id")
	projectIDStr := r.URL.Query().Get("project_id")
	employeeID, err := strconv.Atoi(employeeIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	projectID, err := strconv.Atoi(projectIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.DeleteEmployeeProject(employeeID, projectID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("deleted"))
}
