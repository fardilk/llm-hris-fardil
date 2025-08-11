package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/llm"
	"github.com/fardilk/llm-hris-fardil/models"
	"github.com/fardilk/llm-hris-fardil/prompt"
)

// In-memory conversation state (for demo; use session/DB for production)
var convState = struct {
	sync.RWMutex
	m map[string]map[string]string // userID -> state map
}{m: make(map[string]map[string]string)}

// Helper to get userID (for demo, use IP)
func getUserID(r *http.Request) string {
	return strings.Split(r.RemoteAddr, ":")[0]
}

// HandleLLMPrompt handles LLM prompt requests, fetches DB context, and calls OpenAI
func HandleLLMPrompt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := getUserID(r)
	convState.Lock()
	if _, ok := convState.m[userID]; !ok {
		convState.m[userID] = make(map[string]string)
	}
	state := convState.m[userID]
	convState.Unlock()

	// 1. Detect intent
	// For testing: always trigger add-employee flow
	if true {
		state["intent"] = "add_employee"

		// Contextual field assignment based on last step
		lastStep := state["last_step"]
		switch lastStep {
		case "ask_count":
			count := prompt.ExtractEmployeeCount(req.Prompt)
			if count == 0 {
				fmt.Sscanf(req.Prompt, "%d", &count)
			}
			if count > 0 {
				state["count"] = fmt.Sprintf("%d", count)
			}
		case "ask_nama":
			// Sanitize to ensure only the name is stored
			if extracted := prompt.ExtractEmployeeName(req.Prompt); extracted != "" {
				state["nama"] = extracted
			} else {
				state["nama"] = prompt.SanitizeName(strings.TrimSpace(req.Prompt))
			}
		case "ask_posisi":
			state["posisi"] = strings.TrimSpace(req.Prompt)
		case "ask_dept":
			state["departemen"] = strings.TrimSpace(req.Prompt)
		case "ask_client":
			state["client"] = strings.TrimSpace(req.Prompt)
		default:
			// Only extract from prompt if not already present
			if state["count"] == "" {
				count := prompt.ExtractEmployeeCount(req.Prompt)
				if count > 0 {
					state["count"] = fmt.Sprintf("%d", count)
				}
			}
			if state["nama"] == "" {
				name := prompt.ExtractEmployeeName(req.Prompt)
				if name != "" {
					state["nama"] = name
				}
			}
			if state["posisi"] == "" {
				if p := prompt.ExtractPosition(req.Prompt); p != "" {
					state["posisi"] = p
				} else if strings.Contains(strings.ToLower(req.Prompt), "posisi") {
					state["posisi"] = strings.TrimSpace(req.Prompt)
				}
			}
			if state["departemen"] == "" {
				if d := prompt.ExtractDepartment(req.Prompt); d != "" {
					state["departemen"] = d
				} else if strings.Contains(strings.ToLower(req.Prompt), "departemen") {
					state["departemen"] = strings.TrimSpace(req.Prompt)
				}
			}
			if state["client"] == "" {
				if c := prompt.ExtractClient(req.Prompt); c != "" {
					state["client"] = c
				} else if strings.Contains(strings.ToLower(req.Prompt), "client") {
					state["client"] = strings.TrimSpace(req.Prompt)
				}
			}
		}

		// Build missing fields list
		missing := []string{}
		if state["count"] == "" {
			missing = append(missing, "count")
		}
		if state["nama"] == "" {
			missing = append(missing, "nama")
		}
		if state["posisi"] == "" {
			missing = append(missing, "posisi")
		}
		if state["departemen"] == "" {
			missing = append(missing, "departemen")
		}
		if state["client"] == "" {
			missing = append(missing, "client")
		}

		// Orchestrate the flow step by step
		if len(missing) > 0 {
			var step, response string
			switch missing[0] {
			case "count":
				step = "ask_count"
				response = "Berapa karyawan yang ingin ditambahkan?"
			case "nama":
				if state["count"] != "1" {
					step = "ask_nama_multi"
					response = "Sebutkan nama-nama karyawan yang ingin ditambahkan."
				} else {
					step = "ask_nama"
					response = "Siapa nama karyawan baru?"
				}
			case "posisi":
				step = "ask_posisi"
				response = "Apa posisinya?"
			case "departemen":
				step = "ask_dept"
				response = "Di departemen apa?"
			case "client":
				step = "ask_client"
				response = "Untuk klien mana karyawan ini akan bekerja?"
			}
			state["last_step"] = step
			writeJSON(w, map[string]interface{}{"response": response, "step": step, "missing": missing})
			return
		}

		// All fields present, validate each before DB update
		deptName := prompt.NormalizeDepartmentName(state["departemen"])
		dept, derr := db.GetDepartmentByName(deptName)
		if derr != nil || dept.ID == 0 {
			state["departemen"] = "" // clear invalid
			state["last_step"] = "ask_dept"
			writeJSON(w, map[string]interface{}{"response": "Departemen tidak ditemukan. Mohon masukkan nama departemen yang valid.", "step": "ask_dept", "missing": []string{"departemen"}})
			return
		}
		posName := prompt.NormalizePositionName(state["posisi"])
		pos, perr := db.GetPositionByName(posName)
		if perr != nil || pos.ID == 0 {
			state["posisi"] = "" // clear invalid
			state["last_step"] = "ask_posisi"
			writeJSON(w, map[string]interface{}{"response": "Posisi tidak ditemukan. Mohon masukkan nama posisi yang valid.", "step": "ask_posisi", "missing": []string{"posisi"}})
			return
		}
		client, cerr := db.GetClientByName(state["client"])
		if cerr != nil || client.ID == 0 {
			state["client"] = "" // clear invalid
			state["last_step"] = "ask_client"
			writeJSON(w, map[string]interface{}{"response": "Klien tidak ditemukan. Mohon masukkan nama klien yang valid.", "step": "ask_client", "missing": []string{"client"}})
			return
		}
		// All valid, now update DB
		cleanName := prompt.SanitizeName(state["nama"]) // final guard
		if cleanName == "" {
			cleanName = state["nama"]
		}
		emp := models.Employee{
			Name:         cleanName,
			DepartmentID: dept.ID,
			PositionID:   pos.ID,
			ClientID:     client.ID,
		}
		if err := db.CreateEmployee(emp); err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal menambahkan karyawan: " + err.Error(), "step": "error", "missing": []string{}})
			return
		}
		resp := "Berhasil! Karyawan " + emp.Name + " telah ditambahkan sebagai " + pos.Name + " di departemen " + dept.Name + " untuk klien " + client.Name + "."
		// Reset state
		convState.Lock()
		delete(convState.m, userID)
		convState.Unlock()
		writeJSON(w, map[string]interface{}{"response": resp, "step": "done", "missing": []string{}})
		return
	}

	// Add agentic orchestration for DutyAssignment
	if prompt.ShouldTriggerEndpoint(req.Prompt) == "/api/duty_assignments" {
		// Extract fields
		employeeName := prompt.ExtractEmployeeName(req.Prompt)
		agenda := prompt.ExtractAgenda(req.Prompt)
		startDate, endDate := prompt.ExtractDateRange(req.Prompt)

		missing := []string{}
		if employeeName == "" {
			missing = append(missing, "employee_name")
		}
		if agenda == "" {
			missing = append(missing, "agenda")
		}
		if startDate == "" {
			missing = append(missing, "start_date")
		}
		// endDate can be empty (defaults to startDate)

		if len(missing) > 0 {
			writeJSON(w, map[string]interface{}{"response": "Missing fields: " + strings.Join(missing, ", "), "missing": missing})
			return
		}

		// Lookup employee
		emp, err := db.GetEmployeeByName(employeeName)
		if err != nil || emp.ID == 0 {
			writeJSON(w, map[string]interface{}{"response": "Employee not found: " + employeeName, "missing": []string{"employee_name"}})
			return
		}
		// Use employee's client_id
		clientID := emp.ClientID

		// Create assignment
		isUnavailable := 1 // always unavailable for agentic prompt
		err = db.CreateDutyAssignment(emp.ID, sql.NullInt32{Int32: int32(clientID), Valid: true}, agenda, startDate, endDate, isUnavailable)
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Failed to create duty assignment: " + err.Error(), "missing": []string{}})
			return
		}
		resp := "Berhasil! Penugasan untuk " + emp.Name + " dengan agenda '" + agenda + "' pada " + startDate
		if endDate != "" {
			resp += " s/d " + endDate
		}
		resp += " telah dibuat."
		convState.Lock()
		delete(convState.m, userID)
		convState.Unlock()
		writeJSON(w, map[string]interface{}{"response": resp, "step": "done", "missing": []string{}})
		return
	}

	// Fallback: normal LLM flow only if not add_employee intent
	response, err := llm.CallOpenAI(req.Prompt, llm.BahasaIndonesia)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"response": response})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
