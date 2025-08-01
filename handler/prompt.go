package prompt

import (
    "encoding/json"
    "net/http"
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

    // TODO: Integrate OpenAI and DB logic here
    resp := PromptResponse{Message: "Received prompt: " + req.Prompt}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}
package handler
