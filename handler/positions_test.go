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

func TestCreatePositionHandler(t *testing.T) {
	pos := models.Position{
		Name: "Test Position",
	}
	body, _ := json.Marshal(pos)
	req := httptest.NewRequest(http.MethodPost, "/api/positions", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreatePositionHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestGetAllPositionsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/positions", nil)
	w := httptest.NewRecorder()
	GetAllPositionsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestGetPositionHandler(t *testing.T) {
	// Assume ID 1 exists
	req := httptest.NewRequest(http.MethodGet, "/api/positions?id=1", nil)
	w := httptest.NewRecorder()
	GetPositionHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdatePositionHandler(t *testing.T) {
	pos := models.Position{
		ID:   1,
		Name: "Updated Position",
	}
	body, _ := json.Marshal(pos)
	req := httptest.NewRequest(http.MethodPut, "/api/positions", bytes.NewReader(body))
	w := httptest.NewRecorder()
	UpdatePositionHandler(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestDeletePositionHandler(t *testing.T) {
	pos := models.Position{
		Name: "Delete Position",
	}
	body, _ := json.Marshal(pos)
	req := httptest.NewRequest(http.MethodPost, "/api/positions", bytes.NewReader(body))
	w := httptest.NewRecorder()
	CreatePositionHandler(w, req)

	reqGet := httptest.NewRequest(http.MethodGet, "/api/positions", nil)
	wGet := httptest.NewRecorder()
	GetAllPositionsHandler(wGet, reqGet)
	var poss []models.Position
	json.Unmarshal(wGet.Body.Bytes(), &poss)
	var lastID int
	for _, p := range poss {
		if p.Name == "Delete Position" {
			lastID = p.ID
		}
	}

	reqDel := httptest.NewRequest(http.MethodDelete, "/api/positions?id="+strconv.Itoa(lastID), nil)
	wDel := httptest.NewRecorder()
	DeletePositionHandler(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, wDel.Code)
	}
}
