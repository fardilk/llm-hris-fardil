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

func TestCreateProjectHandler(t *testing.T) {
	// Create a client first
	client := models.Client{
		Name: "Test Project Client",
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
		if c.Name == "Test Project Client" {
			clientID = c.ID
		}
	}

	project := models.Project{
		Name:     "Test Project",
		ClientID: clientID,
	}
	body, _ := json.Marshal(project)
	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateProjectHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllProjectsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	w := httptest.NewRecorder()
	GetAllProjectsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetProjectHandler(t *testing.T) {
	// Assume ID 1 exists
	req := httptest.NewRequest(http.MethodGet, "/api/projects?id=1", nil)
	w := httptest.NewRecorder()
	GetProjectHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateProjectHandler(t *testing.T) {
	// Create a client first
	client := models.Client{
		Name: "Update Project Client",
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
		if c.Name == "Update Project Client" {
			clientID = c.ID
		}
	}

	project := models.Project{
		ID:       1,
		Name:     "Updated Project",
		ClientID: clientID,
	}
	body, _ := json.Marshal(project)
	req := httptest.NewRequest(http.MethodPut, "/api/projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdateProjectHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeleteProjectHandler(t *testing.T) {
	// Create a client first
	client := models.Client{
		Name: "Delete Project Client",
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
		if c.Name == "Delete Project Client" {
			clientID = c.ID
		}
	}

	project := models.Project{
		Name:     "Delete Project",
		ClientID: clientID,
	}
	body, _ := json.Marshal(project)
	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateProjectHandler(w, req)

	reqGet := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	wGet := httptest.NewRecorder()
	GetAllProjectsHandler(wGet, reqGet)
	var projects []models.Project
	json.Unmarshal(wGet.Body.Bytes(), &projects)
	var lastID int
	for _, p := range projects {
		if p.Name == "Delete Project" {
			lastID = p.ID
		}
	}

	reqDel := httptest.NewRequest(http.MethodDelete, "/api/projects?id="+strconv.Itoa(lastID), nil)
	wDel := httptest.NewRecorder()
	DeleteProjectHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
