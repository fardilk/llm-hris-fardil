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

func TestCreateClientHandler(t *testing.T) {
	client := models.Client{
		Name: "Test Client",
	}
	body, _ := json.Marshal(client)
	req := httptest.NewRequest(http.MethodPost, "/api/clients", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateClientHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllClientsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
	w := httptest.NewRecorder()
	GetAllClientsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetClientHandler(t *testing.T) {
	// Assume ID 1 exists
	req := httptest.NewRequest(http.MethodGet, "/api/clients?id=1", nil)
	w := httptest.NewRecorder()
	GetClientHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateClientHandler(t *testing.T) {
	client := models.Client{
		ID:   1,
		Name: "Updated Client",
	}
	body, _ := json.Marshal(client)
	req := httptest.NewRequest(http.MethodPut, "/api/clients", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdateClientHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeleteClientHandler(t *testing.T) {
	client := models.Client{
		Name: "Delete Client",
	}
	body, _ := json.Marshal(client)
	req := httptest.NewRequest(http.MethodPost, "/api/clients", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreateClientHandler(w, req)

	reqGet := httptest.NewRequest(http.MethodGet, "/api/clients", nil)
	wGet := httptest.NewRecorder()
	GetAllClientsHandler(wGet, reqGet)
	var clients []models.Client
	json.Unmarshal(wGet.Body.Bytes(), &clients)
	var lastID int
	for _, c := range clients {
		if c.Name == "Delete Client" {
			lastID = c.ID
		}
	}

	reqDel := httptest.NewRequest(http.MethodDelete, "/api/clients?id="+strconv.Itoa(lastID), nil)
	wDel := httptest.NewRecorder()
	DeleteClientHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
