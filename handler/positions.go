package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/models"
)

func CreatePositionHandler(w http.ResponseWriter, r *http.Request) {
	var pos models.Position
	if err := json.NewDecoder(r.Body).Decode(&pos); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.CreatePosition(pos); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(pos)
}

func GetAllPositionsHandler(w http.ResponseWriter, r *http.Request) {
	poss, err := db.GetAllPositions()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(poss)
}

func GetPositionHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	pos, err := db.GetPositionByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pos)
}

func UpdatePositionHandler(w http.ResponseWriter, r *http.Request) {
	var pos models.Position
	if err := json.NewDecoder(r.Body).Decode(&pos); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.UpdatePosition(pos); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pos)
}

func DeletePositionHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := db.DeletePosition(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("deleted"))
}
