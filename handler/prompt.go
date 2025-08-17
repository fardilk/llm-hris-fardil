package handler

import (
	"encoding/json"
	"net/http"

	"github.com/fardilk/llm-hris-fardil/llm"
)

type PromptRequest struct {
	Prompt string `json:"prompt"`
}

type PromptResponse struct {
	Message string `json:"message"`
}

func HandlePrompt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req PromptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Simple proxy to OpenAI in Bahasa Indonesia for compatibility
	msg, err := llm.CallOpenAI(req.Prompt, llm.BahasaIndonesia)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(PromptResponse{Message: "Gagal menghubungi OpenAI: " + err.Error()})
		return
	}
	resp := PromptResponse{Message: msg}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
