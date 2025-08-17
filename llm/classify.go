package llm

import (
	"encoding/json"
	"os"
)

// IntentResult represents the classifier output.
type IntentResult struct {
	Intent     string  `json:"intent"`
	Confidence float64 `json:"confidence"`
}

// ClassifyIntent uses OpenAI to classify a prompt into a small set of intents.
// If OPENAI_API_KEY is not set, returns an empty result and no error (caller can fallback).
// Intents: add_employee, duty_assignment, availability, entity_query, payroll, general_chat, out_of_scope
func ClassifyIntent(prompt string) (IntentResult, error) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		return IntentResult{}, nil
	}
	system := "Anda adalah pengklasifikasi intent untuk sistem HR. Kembalikan satu baris JSON saja, tanpa teks lain, dengan field: intent dan confidence. intent harus salah satu dari: add_employee, duty_assignment, availability, entity_query, payroll, general_chat, out_of_scope. confidence angka 0..1. Contoh: {\"intent\":\"add_employee\",\"confidence\":0.92}"
	p := "Klasifikasikan intent untuk input berikut. Balas HANYA JSON valid (tanpa komentar, tanpa markdown).\nInput: " + prompt
	// Force JSON-only output via system instruction.
	resp, err := CallOpenAIWithSystem(system, p)
	if err != nil {
		return IntentResult{}, err
	}
	var out IntentResult
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		// If the model returns non-JSON, let caller fallback silently.
		return IntentResult{}, nil
	}
	return out, nil
}
