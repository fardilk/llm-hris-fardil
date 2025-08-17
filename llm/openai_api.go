package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
)

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Language is the type for language selection in LLM
type Language string

const (
	BahasaIndonesia Language = "id"
	English         Language = "en"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// CallOpenAI sends a prompt to OpenAI and returns the response. Language can be "id" (Bahasa Indonesia) or "en" (English)
func CallOpenAI(prompt string, lang ...Language) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return "", errors.New("OPENAI_API_KEY not set")
	}
	language := BahasaIndonesia
	if len(lang) > 0 {
		language = lang[0]
	}
	systemPrompt := "Jawablah semua pertanyaan dalam Bahasa Indonesia, apapun pertanyaannya, termasuk sapaan, kata tunggal, atau pertanyaan dalam bahasa lain. Selalu balas dalam Bahasa Indonesia, jangan pernah gunakan bahasa lain. Jika pertanyaan sangat singkat atau hanya sapaan, tetap balas dalam Bahasa Indonesia. Jika pengguna menulis 'konfirmasi: ya/tidak' dalam prompt, anggap itu sebagai keputusan final."
	if language == English {
		systemPrompt = "Please answer all questions in English, no matter what language or how short the question is. Never use any language other than English. If the question is a greeting or a single word, still reply in English."
	}

	// Add prefix for short/greeting prompts to force Bahasa Indonesia
	greetings := []string{"halo", "hai", "hello", "hi", "selamat pagi", "selamat siang", "selamat sore", "selamat malam"}
	trimmedPrompt := strings.TrimSpace(strings.ToLower(prompt))
	isGreeting := false
	for _, g := range greetings {
		if strings.HasPrefix(trimmedPrompt, g) || trimmedPrompt == g {
			isGreeting = true
			break
		}
	}
	if isGreeting || len([]rune(trimmedPrompt)) < 15 {
		prompt = "Tolong jawab dalam Bahasa Indonesia, sebagai asisten HR: " + prompt
	}
	requestBody := OpenAIRequest{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		},
	}
	b, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}
	// Log request without API key (safe payload)
	func() {
		// Avoid logging very long prompts in prod; here it's fine for debug
		if len(b) > 0 {
			log.Printf("[OPENAI REQ] %s", string(b))
		}
	}()
	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// Organization ID is optional - only set if provided
	orgID := os.Getenv("OPENAI_ORG_ID")
	if orgID != "" {
		req.Header.Set("OpenAI-Organization", orgID)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var openaiResp OpenAIResponse
	// Read the raw response body for debugging
	rawBody := new(bytes.Buffer)
	rawBody.ReadFrom(resp.Body)
	log.Printf("[OPENAI RESP] %s", rawBody.String())
	// Decode from rawBody
	if err := json.Unmarshal(rawBody.Bytes(), &openaiResp); err != nil {
		return "", err
	}
	if len(openaiResp.Choices) == 0 {
		// Return the raw response for debugging
		return "", errors.New("no choices returned from OpenAI. Raw response: " + rawBody.String())
	}
	return openaiResp.Choices[0].Message.Content, nil
}

// CallOpenAIWithSystem allows a custom system prompt and raw user prompt; returns assistant content.
func CallOpenAIWithSystem(systemPrompt, userPrompt string) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return "", errors.New("OPENAI_API_KEY not set")
	}
	requestBody := OpenAIRequest{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	}
	b, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	if orgID := os.Getenv("OPENAI_ORG_ID"); orgID != "" {
		req.Header.Set("OpenAI-Organization", orgID)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var openaiResp OpenAIResponse
	rawBody := new(bytes.Buffer)
	rawBody.ReadFrom(resp.Body)
	log.Printf("[OPENAI RESP] %s", rawBody.String())
	if err := json.Unmarshal(rawBody.Bytes(), &openaiResp); err != nil {
		return "", err
	}
	if len(openaiResp.Choices) == 0 {
		return "", errors.New("no choices returned from OpenAI")
	}
	return openaiResp.Choices[0].Message.Content, nil
}
