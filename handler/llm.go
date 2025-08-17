package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/llm"
	"github.com/fardilk/llm-hris-fardil/models"
	"github.com/fardilk/llm-hris-fardil/prompt"
)

var (
	// match e.g. "posisi: Staff" anywhere in the input, capture up to comma/semicolon/newline
	rePosisi = regexp.MustCompile(`(?i)(?:posisi|position)\s*[:\-]\s*([^,;\n]+)`)
	reDept   = regexp.MustCompile(`(?i)(?:departemen|department)\s*[:\-]\s*([^,;\n]+)`)
	reClient = regexp.MustCompile(`(?i)(?:client|klien)\s*[:\-]\s*([^,;\n]+)`)
)

// In-memory conversation state (for demo; use session/DB for production)
var convState = struct {
	sync.RWMutex
	m map[string]map[string]string // userID -> state map
}{m: make(map[string]map[string]string)}

// Configurable fuzzy threshold for employee suggestions (0..1). Default 0.6
var fuzzyEmpMinSim = loadFuzzyEmpMinSim()

func loadFuzzyEmpMinSim() float64 {
	if v := os.Getenv("FUZZY_EMP_MIN_SIM"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 1 {
			return f
		}
	}
	return 0.6
}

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
	// Ensure a per-user state map exists and implement idle timeout reset.
	convState.Lock()
	if _, ok := convState.m[userID]; !ok {
		convState.m[userID] = make(map[string]string)
	}
	state := convState.m[userID]
	// If the user was idle for >= 60 seconds, reset their conversation state.
	if lastStr, ok := state["last_seen"]; ok {
		if t, err := strconv.ParseInt(lastStr, 10, 64); err == nil {
			if time.Now().Unix()-t >= 60 {
				// reset state map for this user
				convState.m[userID] = make(map[string]string)
				state = convState.m[userID]
			}
		}
	}
	// update last_seen for this incoming request
	state["last_seen"] = fmt.Sprintf("%d", time.Now().Unix())
	convState.Unlock()

	lower := strings.ToLower(req.Prompt)
	endpoint := prompt.ShouldTriggerEndpoint(req.Prompt)

	// If the parser explicitly signaled an add-employee intent or the
	// user used an add-verb variant, prefer that over the classifier so
	// we treat any 'tambah/menambah/nambahin' wording as add_employee.
	reAdd := regexp.MustCompile(`(?i)\b(tambah|tambahin|tambahkan|menambah|menambahkan|tambahkan|nambah|nambahin|add)\b`)
	parserAdd := reAdd.MatchString(lower) || endpoint == "/api/employees"

	// Optional LLM-based classifier to strengthen context decisions
	cls, _ := llm.ClassifyIntent(req.Prompt)
	// Normalize classifier outputs
	clsIntent := strings.ToLower(cls.Intent)
	clsConf := cls.Confidence

	// Quick list helpers: if user asks for lists, return them directly
	trimmed := strings.TrimSpace(lower)

	// Count total employees (avoid overshadowing other queries like per client/position/department)
	if strings.Contains(trimmed, "hitung total karyawan") || (strings.Contains(trimmed, "total karyawan") && !strings.Contains(trimmed, "per client") && !strings.Contains(trimmed, "posisi") && !strings.Contains(trimmed, "departemen")) {
		if n, err := db.GetEmployeeCount(); err == nil {
			writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Total karyawan saat ini: %d", n)})
			return
		}
	}

	// Count and list by position
	if strings.Contains(trimmed, "tampilkan jumlah dan daftar karyawan untuk posisi") || strings.Contains(trimmed, "daftar karyawan untuk posisi") {
		pos := prompt.ExtractPosition(req.Prompt)
		if pos == "" {
			if m := rePosisi.FindStringSubmatch(req.Prompt); len(m) > 1 {
				pos = strings.TrimSpace(m[1])
			}
		}
		if pos != "" {
			pos = prompt.NormalizePositionName(pos)
			if list, err := db.GetEmployeesFiltered(pos, "", ""); err == nil {
				names := []string{}
				for _, e := range list {
					names = append(names, e.Name)
				}
				writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Posisi %s: %d karyawan%s", pos, len(list), func() string {
					if len(list) == 0 {
						return ""
					}
					return ": " + strings.Join(names, ", ")
				}())})
				return
			}
		}
	}

	// Also support prompts like: "(Tampilkan) daftar karyawan Supervisor" (without the phrase 'untuk posisi')
	if strings.Contains(trimmed, "daftar karyawan") && !strings.Contains(trimmed, "departemen") && !strings.Contains(trimmed, "client") && !strings.Contains(trimmed, "klien") {
		pos := prompt.ExtractPosition(req.Prompt)
		if pos == "" {
			// Try to capture the word(s) right after 'daftar karyawan'
			re := regexp.MustCompile(`(?i)daftar\s+karyawan\s+([^,;\n]+)`) // take up to delimiter
			if m := re.FindStringSubmatch(req.Prompt); len(m) > 1 {
				pos = strings.TrimSpace(m[1])
			}
			// As a fallback, match any known position name mentioned in the prompt
			if pos == "" {
				if poss, err := db.GetAllPositions(); err == nil {
					lp := strings.ToLower(req.Prompt)
					for _, p := range poss {
						if strings.Contains(lp, strings.ToLower(p.Name)) {
							pos = p.Name
							break
						}
					}
				}
			}
		}
		if pos != "" {
			pos = prompt.NormalizePositionName(pos)
			if p, _ := db.GetPositionByName(pos); p.ID > 0 {
				if list, err := db.GetEmployeesFiltered(pos, "", ""); err == nil {
					names := make([]string, 0, len(list))
					for _, e := range list {
						names = append(names, e.Name)
					}
					writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Berikut adalah daftar karyawan %s%s", pos, func() string {
						if len(names) == 0 {
							return ": (tidak ada)"
						}
						return ": " + strings.Join(names, ", ")
					}())})
					return
				}
			}
		}
	}

	// Count and list by department
	if strings.Contains(trimmed, "tampilkan jumlah dan daftar karyawan untuk departemen") || strings.Contains(trimmed, "daftar karyawan untuk departemen") {
		dep := prompt.ExtractDepartment(req.Prompt)
		if dep == "" {
			if m := reDept.FindStringSubmatch(req.Prompt); len(m) > 1 {
				dep = strings.TrimSpace(m[1])
			}
		}
		if dep != "" {
			dep = prompt.NormalizeDepartmentName(dep)
			if list, err := db.GetEmployeesFiltered("", dep, ""); err == nil {
				names := []string{}
				for _, e := range list {
					names = append(names, e.Name)
				}
				writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Departemen %s: %d karyawan%s", dep, len(list), func() string {
					if len(list) == 0 {
						return ""
					}
					return ": " + strings.Join(names, ", ")
				}())})
				return
			}
		}
	}

	// Count and list per client employed (grouped)
	if strings.Contains(trimmed, "tampilkan jumlah karyawan per client") || strings.Contains(trimmed, "jumlah karyawan per client") ||
		strings.Contains(trimmed, "kelompokkan karyawan per client") || (strings.Contains(trimmed, "kelompok") && strings.Contains(trimmed, "client")) ||
		(strings.Contains(trimmed, "group") && strings.Contains(trimmed, "client")) {
		if m, err := db.EmployeesPerClient(); err == nil {
			parts := []string{}
			for c, names := range m {
				parts = append(parts, fmt.Sprintf("%s: %d%s", c, len(names), func() string {
					if len(names) == 0 {
						return ""
					}
					return ": " + strings.Join(names, ", ")
				}()))
			}
			writeJSON(w, map[string]interface{}{"response": strings.Join(parts, "; ")})
			return
		}
	}

	// Also support: "daftar karyawan departemen <NamaDepartemen>"
	if strings.Contains(trimmed, "daftar karyawan") && (strings.Contains(trimmed, "departemen") || strings.Contains(trimmed, "department")) {
		dep := prompt.ExtractDepartment(req.Prompt)
		if dep == "" {
			re := regexp.MustCompile(`(?i)daftar\s+karyawan\s+(?:departemen|department)\s+([^,;\n]+)`)
			if m := re.FindStringSubmatch(req.Prompt); len(m) > 1 {
				dep = strings.TrimSpace(m[1])
			}
			if dep == "" {
				if deps, err := db.GetAllDepartments(); err == nil {
					lp := strings.ToLower(req.Prompt)
					for _, d := range deps {
						if strings.Contains(lp, strings.ToLower(d.Name)) {
							dep = d.Name
							break
						}
					}
				}
			}
		}
		if dep != "" {
			dep = prompt.NormalizeDepartmentName(dep)
			if d, _ := db.GetDepartmentByName(dep); d.ID > 0 {
				if list, err := db.GetEmployeesFiltered("", dep, ""); err == nil {
					names := make([]string, 0, len(list))
					for _, e := range list {
						names = append(names, e.Name)
					}
					writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Berikut adalah daftar karyawan departemen %s%s", dep, func() string {
						if len(names) == 0 {
							return ": (tidak ada)"
						}
						return ": " + strings.Join(names, ", ")
					}())})
					return
				}
			}
		}
	}

	// Also support: "daftar karyawan (client|klien) <NamaClient>"
	if strings.Contains(trimmed, "daftar karyawan") && (strings.Contains(trimmed, "client") || strings.Contains(trimmed, "klien")) {
		cname := prompt.ExtractClient(req.Prompt)
		if cname == "" {
			re := regexp.MustCompile(`(?i)daftar\s+karyawan\s+(?:client|klien)\s+([^,;\n]+)`)
			if m := re.FindStringSubmatch(req.Prompt); len(m) > 1 {
				cname = strings.TrimSpace(m[1])
			}
			if cname == "" {
				if cls, err := db.GetAllClients(); err == nil {
					lp := strings.ToLower(req.Prompt)
					for _, c := range cls {
						if strings.Contains(lp, strings.ToLower(c.Name)) {
							cname = c.Name
							break
						}
					}
				}
			}
		}
		if cname != "" {
			if cl, _ := db.GetClientByName(cname); cl.ID > 0 {
				if list, err := db.GetEmployeesFiltered("", "", cl.Name); err == nil {
					names := make([]string, 0, len(list))
					for _, e := range list {
						names = append(names, e.Name)
					}
					writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Berikut adalah daftar karyawan untuk klien %s%s", cl.Name, func() string {
						if len(names) == 0 {
							return ": (tidak ada)"
						}
						return ": " + strings.Join(names, ", ")
					}())})
					return
				}
			}
		}
	}

	// "Switch topic" quick action: the user can type 'ganti topik', 'switch topic', or 'ubah topik'.
	if strings.Contains(trimmed, "ganti topik") || strings.Contains(trimmed, "switch topic") || strings.Contains(trimmed, "ubah topik") {
		// Inline confirm allows immediate reset
		if yn := parseInlineConfirm(req.Prompt); yn == 1 {
			convState.Lock()
			delete(convState.m, userID)
			convState.Unlock()
			writeJSON(w, map[string]interface{}{"response": "Topik direset. Silakan lanjutkan dengan topik baru.", "step": "reset"})
			return
		}
		state["switch_topic_pending"] = "1"
		writeJSON(w, map[string]interface{}{"response": "Ganti topik dan reset percakapan ini? (ya/tidak)", "step": "switch_topic_confirm"})
		return
	}

	// If a switch-topic confirmation is pending, interpret the user's reply now
	if state["switch_topic_pending"] == "1" {
		yn := parseYesNo(req.Prompt)
		if yn == -1 {
			writeJSON(w, map[string]interface{}{"response": "Ganti topik dan reset percakapan ini? (ya/tidak)", "step": "switch_topic_confirm"})
			return
		}
		// Clear pending flag regardless of decision
		delete(state, "switch_topic_pending")
		if yn == 1 {
			convState.Lock()
			delete(convState.m, userID)
			convState.Unlock()
			writeJSON(w, map[string]interface{}{"response": "Topik direset. Silakan lanjutkan dengan topik baru.", "step": "reset"})
			return
		}
		// If user said no, continue with current flow without resetting
	}

	// Allow user to reset/cancel the current conversational session explicitly
	if trimmed == "reset" || trimmed == "batal" || trimmed == "cancel" || trimmed == "batalkan" {
		convState.Lock()
		delete(convState.m, userID)
		convState.Unlock()
		writeJSON(w, map[string]interface{}{"response": "Sesi percakapan telah direset. Silakan mulai lagi.", "step": "reset"})
		return
	}
	if trimmed == "daftar departemen" || trimmed == "list departemen" {
		deps, err := db.GetAllDepartments()
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal mengambil daftar departemen: " + err.Error()})
			return
		}
		names := make([]string, 0, len(deps))
		for _, d := range deps {
			names = append(names, d.Name)
		}
		writeJSON(w, map[string]interface{}{"response": "Daftar departemen: " + strings.Join(names, ", ")})
		return
	}
	if trimmed == "daftar posisi" || trimmed == "list posisi" {
		poss, err := db.GetAllPositions()
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal mengambil daftar posisi: " + err.Error()})
			return
		}
		names := make([]string, 0, len(poss))
		for _, p := range poss {
			names = append(names, p.Name)
		}
		writeJSON(w, map[string]interface{}{"response": "Daftar posisi: " + strings.Join(names, ", ")})
		return
	}
	if trimmed == "daftar klien" || trimmed == "daftar client" || trimmed == "list klien" || trimmed == "list client" {
		cls, err := db.GetAllClients()
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal mengambil daftar klien: " + err.Error()})
			return
		}
		names := make([]string, 0, len(cls))
		for _, c := range cls {
			names = append(names, c.Name)
		}
		writeJSON(w, map[string]interface{}{"response": "Daftar klien: " + strings.Join(names, ", ")})
		return
	}

	// Availability intent: answer directly using API, then keep chat open
	if endpoint == "/api/availability" {
		// Try strict first, then fuzzy
		start, end := prompt.ExtractDateRange(req.Prompt)
		if start == "" {
			start, end = prompt.ExtractDateRangeFuzzy(req.Prompt, time.Now().UTC())
		}
		if start == "" {
			writeJSON(w, map[string]interface{}{"response": "Untuk mengecek siapa yang tersedia, sebutkan tanggalnya. Contoh: 'siapa yang tersedia besok' atau 'siapa yang tersedia 2025-09-01'."})
			return
		}
		// Extract optional filters
		filters := []int{}
		deptName := prompt.ExtractDepartment(req.Prompt)
		posName := prompt.ExtractPosition(req.Prompt)
		if deptName != "" {
			deptName = prompt.NormalizeDepartmentName(deptName)
			if dept, err := db.GetDepartmentByName(deptName); err == nil && dept.ID > 0 {
				filters = append(filters, dept.ID)
				if posName != "" {
					if pos, err := db.GetPositionByName(prompt.NormalizePositionName(posName)); err == nil && pos.ID > 0 {
						filters = append(filters, pos.ID)
					}
				}
			}
		}
		var emps []models.Employee
		var err error
		if len(filters) == 0 {
			emps, err = db.GetAvailableEmployees(start, end)
		} else if len(filters) == 1 {
			emps, err = db.GetAvailableEmployees(start, end, filters[0])
		} else {
			emps, err = db.GetAvailableEmployees(start, end, filters[0], filters[1])
		}
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal mengambil data ketersediaan: " + err.Error()})
			return
		}
		names := make([]string, 0, len(emps))
		for _, e := range emps {
			names = append(names, e.Name)
		}
		resp := "Yang tersedia " + start
		if end != "" && end != start {
			resp += " s/d " + end
		}
		if len(names) == 0 {
			resp += ": (tidak ada)"
		} else {
			resp += ": " + strings.Join(names, ", ")
		}
		writeJSON(w, map[string]interface{}{"response": resp})
		return
	}

	// Unavailable employees on a date/range and re-availability helpers
	if strings.Contains(trimmed, "sedang ditugaskan") || strings.Contains(trimmed, "tidak tersedia pada") {
		start, end := prompt.ExtractDateRange(req.Prompt)
		if start == "" {
			start, end = prompt.ExtractDateRangeFuzzy(req.Prompt, time.Now().UTC())
		}
		if start == "" {
			writeJSON(w, map[string]interface{}{"response": "Sebutkan tanggalnya. Contoh: 'sedang ditugaskan 2025-08-20 s/d 2025-08-22'."})
			return
		}
		if list, err := db.GetDutyAssignmentsInWindow(start, end); err == nil {
			// Map employee IDs to names
			names := []string{}
			for _, da := range list {
				if emp, err := db.GetEmployeeByID(da.EmployeeID); err == nil && emp.ID > 0 {
					names = append(names, emp.Name)
				}
			}
			resp := "Yang sedang ditugaskan " + start
			if end != "" && end != start {
				resp += " s/d " + end
			}
			if len(names) == 0 {
				resp += ": (tidak ada)"
			} else {
				resp += ": " + strings.Join(names, ", ")
			}
			writeJSON(w, map[string]interface{}{"response": resp})
			return
		}
	}

	// Re-availability: "Kapan karyawan X akan tersedia ..."
	if strings.Contains(trimmed, "kapan karyawan") && strings.Contains(trimmed, "tersedia") {
		name := prompt.ExtractEmployeeName(req.Prompt)
		if name == "" {
			writeJSON(w, map[string]interface{}{"response": "Sebutkan namanya, misal: 'Kapan karyawan atas nama Budi Santoso akan tersedia?'"})
			return
		}
		emp, err := db.GetEmployeeByName(name)
		if err != nil || emp.ID == 0 {
			if cand, sim, ferr := db.FindEmployeeByNameFuzzy(name); ferr == nil && sim >= fuzzyEmpMinSim && cand.ID > 0 {
				emp = cand
			} else {
				writeJSON(w, map[string]interface{}{"response": "Nama pegawai tidak ditemukan."})
				return
			}
		}
		// find latest ongoing/next assignment and compute next available date
		list, _ := db.GetDutyAssignmentsByEmployee(emp.ID)
		// use UTC date-only for comparisons
		today := time.Now().UTC().Truncate(24 * time.Hour)
		// default availability is tomorrow
		availTime := today.AddDate(0, 0, 1)
		for _, da := range list {
			if tEnd, err := parseDateLenient(da.EndDate); err == nil {
				// normalize to UTC date-only
				tEnd = tEnd.UTC().Truncate(24 * time.Hour)
				// if assignment ends today or in the future, candidate avail is end+1
				if !tEnd.Before(today) {
					cand := tEnd.AddDate(0, 0, 1)
					if cand.After(availTime) {
						availTime = cand
					}
				}
			}
		}
		// ensure availability is strictly after today
		if !availTime.After(today) {
			availTime = today.AddDate(0, 0, 1)
		}
		writeJSON(w, map[string]interface{}{"response": fmt.Sprintf("Karyawan %s akan tersedia untuk diassign mulai %s", emp.Name, formatDateDisplay(availTime))})
		return
	}

	// Assignment verification: "Cek penugasan karyawan X pada periode Y s/d Z"
	if strings.Contains(trimmed, "cek penugasan karyawan") {
		name := prompt.ExtractEmployeeName(req.Prompt)
		start, end := prompt.ExtractDateRange(req.Prompt)
		if name == "" || start == "" {
			writeJSON(w, map[string]interface{}{"response": "Sebutkan nama dan periode. Contoh: 'Cek penugasan karyawan atas nama Budi Santoso pada periode 2025-08-20 s/d 2025-08-22'"})
			return
		}
		emp, err := db.GetEmployeeByName(name)
		if err != nil || emp.ID == 0 {
			writeJSON(w, map[string]interface{}{"response": "Nama pegawai tidak ditemukan."})
			return
		}
		list, err := db.GetDutyAssignmentsByEmployeeInWindow(emp.ID, start, end)
		if err != nil || len(list) == 0 {
			writeJSON(w, map[string]interface{}{"response": "Tidak ada penugasan pada periode tersebut."})
			return
		}
		da := list[0]
		// Parse dates leniently (DB may return DATE or timestamp strings)
		t1, err1 := parseDateLenient(da.StartDate)
		t2, err2 := parseDateLenient(da.EndDate)
		dur := 1
		if err1 == nil && err2 == nil {
			// inclusive days
			dur = int(t2.Sub(t1).Hours()/24) + 1
			if dur < 1 {
				dur = 1
			}
		}
		// Resolve client: assignment may carry client_id, otherwise fall back to employee's client
		clientName := "-"
		if da.ClientID != nil && *da.ClientID > 0 {
			if cli, e := db.GetClientByID(*da.ClientID); e == nil {
				clientName = cli.Name
			}
		} else {
			// try employee's client
			if emp, e := db.GetEmployeeByID(da.EmployeeID); e == nil && emp.ID > 0 {
				if emp.ClientID > 0 {
					if cli, e2 := db.GetClientByID(emp.ClientID); e2 == nil {
						clientName = cli.Name
					}
				}
			}
		}
		// Format dates for display
		startDisp := da.StartDate
		endDisp := da.EndDate
		if err1 == nil {
			startDisp = formatDateDisplay(t1)
		}
		if err2 == nil {
			endDisp = formatDateDisplay(t2)
		}
		text := fmt.Sprintf("karyawan ini sudah ditugaskan ke perusahaan %s, selama %d hari, dari tanggal %s sampai %s", clientName, dur, startDisp, endDisp)
		writeJSON(w, map[string]interface{}{"response": text})
		return
	}

	// Employees assigned for a specific client within specific days
	if (strings.Contains(trimmed, "ditugaskan untuk client") || strings.Contains(trimmed, "ditugaskan untuk klien") || strings.Contains(trimmed, "untuk client")) && (strings.Contains(trimmed, "periode") || strings.Contains(trimmed, "s/d") || strings.Contains(trimmed, "tanggal") || strings.Contains(trimmed, "sampai")) {
		cname := prompt.ExtractClient(req.Prompt)
		if cname == "" {
			if m := reClient.FindStringSubmatch(req.Prompt); len(m) > 1 {
				cname = strings.TrimSpace(m[1])
			}
		}
		start, end := prompt.ExtractDateRange(req.Prompt)
		if start == "" {
			start, end = prompt.ExtractDateRangeFuzzy(req.Prompt, time.Now().UTC())
		}
		if cname == "" || start == "" {
			writeJSON(w, map[string]interface{}{"response": "Sebutkan client dan periode. Contoh: 'Daftar karyawan yang ditugaskan untuk client: PT Telkom pada periode 2025-08-20 s/d 2025-08-22'"})
			return
		}
		cli, err := db.GetClientByName(cname)
		if err != nil || cli.ID == 0 {
			writeJSON(w, map[string]interface{}{"response": "Nama client tidak ditemukan."})
			return
		}
		asgs, err := db.GetDutyAssignmentsInWindow(start, end)
		if err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal mengambil data penugasan."})
			return
		}
		uniq := map[int]bool{}
		names := []string{}
		for _, da := range asgs {
			if da.ClientID != nil && *da.ClientID == cli.ID {
				if !uniq[da.EmployeeID] {
					if emp, e := db.GetEmployeeByID(da.EmployeeID); e == nil && emp.ID > 0 {
						uniq[da.EmployeeID] = true
						names = append(names, emp.Name)
					}
				}
			}
		}
		resp := fmt.Sprintf("Karyawan yang ditugaskan untuk %s pada %s", cli.Name, start)
		if end != "" && end != start {
			resp += fmt.Sprintf(" s/d %s", end)
		}
		if len(names) == 0 {
			resp += ": (tidak ada)"
		} else {
			resp += ": " + strings.Join(names, ", ")
		}
		writeJSON(w, map[string]interface{}{"response": resp})
		return
	}

	// DutyAssignment conversational flow (with fuzzy date)
	if endpoint == "/api/duty_assignments" || state["intent"] == "duty_assignment" {
		// Switch context cleanly if coming from another intent
		if state["intent"] != "duty_assignment" {
			convState.Lock()
			convState.m[userID] = map[string]string{"intent": "duty_assignment"}
			state = convState.m[userID]
			convState.Unlock()
		}
		state["intent"] = "duty_assignment"

		// Current collected fields
		daEmp := state["da_employee_name"]
		daAgenda := state["da_agenda"]
		daStart := state["da_start_date"]
		daEnd := state["da_end_date"]
		daUnavailable := state["da_is_unavailable"] // optional, default 1
		daDur := state["da_duration_days"]          // optional
		daConfirmedID := state["da_confirmed_emp_id"]
		daClientID := state["da_client_id"] // optional override

		// Handle last step assignment
		last := state["da_last_step"]
		progress := false
		switch last {
		case "ask_da_employee_name":
			if name := prompt.ExtractEmployeeName(req.Prompt); name != "" {
				daEmp = name
				state["da_employee_name"] = daEmp
				progress = true
			} else {
				// fallback: take trimmed
				state["da_employee_name"] = strings.TrimSpace(req.Prompt)
				daEmp = state["da_employee_name"]
				progress = true
			}
		case "confirm_da_employee_name":
			yn := parseYesNo(req.Prompt)
			candName := state["da_candidate_emp_name"]
			candID := state["da_candidate_emp_id"]
			if yn == 1 {
				// confirmed
				state["da_employee_name"] = candName
				state["da_confirmed_emp_id"] = candID
				// clear candidates and proceed
				delete(state, "da_candidate_emp_name")
				delete(state, "da_candidate_emp_id")
				state["da_last_step"] = ""
				daEmp = candName
				daConfirmedID = candID
				progress = true
			} else if yn == 0 {
				// rejected, ask again
				delete(state, "da_candidate_emp_name")
				delete(state, "da_candidate_emp_id")
				state["da_last_step"] = "ask_da_employee_name"
				writeJSON(w, map[string]interface{}{"response": "Baik, penugasan untuk atas nama siapa? Sebutkan dengan format 'atas nama <Nama>'.", "step": "ask_da_employee_name", "missing": []string{"employee_name"}})
				return
			} else {
				// ask to answer yes/no
				state["da_last_step"] = "confirm_da_employee_name"
				writeJSON(w, map[string]interface{}{"response": "Konfirmasi: maksud Anda " + candName + "? (ya/tidak)", "step": "confirm_da_employee_name"})
				return
			}
		case "ask_da_agenda":
			if ag := prompt.ExtractAgenda(req.Prompt); ag != "" {
				daAgenda = ag
				state["da_agenda"] = daAgenda
				progress = true
			} else {
				state["da_agenda"] = strings.TrimSpace(req.Prompt)
				daAgenda = state["da_agenda"]
				progress = true
			}
		case "ask_da_start_date":
			if s, e := prompt.ExtractDateRange(req.Prompt); s != "" {
				state["da_start_date"] = s
				state["da_end_date"] = e
				daStart, daEnd = s, e
				progress = true
			}
		case "ask_da_end_date":
			if _, e := prompt.ExtractDateRange(req.Prompt); e != "" {
				state["da_end_date"] = e
				daEnd = e
				progress = true
			} else {
				state["da_end_date"] = strings.TrimSpace(req.Prompt)
				daEnd = state["da_end_date"]
				progress = true
			}
		case "ask_da_is_unavailable":
			if v := parseUnavailableFlag(req.Prompt); v == "0" || v == "1" {
				state["da_is_unavailable"] = v
				daUnavailable = v
				progress = true
			}
		case "ask_da_client":
			c := prompt.ExtractClient(req.Prompt)
			if c == "" {
				c = strings.TrimSpace(req.Prompt)
			}
			if c != "" {
				if cl, err := db.GetClientByName(c); err == nil && cl.ID > 0 {
					state["da_client_id"] = fmt.Sprintf("%d", cl.ID)
					daClientID = state["da_client_id"]
					progress = true
				}
			}
		}

		// Pre-extract on new prompts when not set yet
		if daEmp == "" {
			if name := prompt.ExtractEmployeeName(req.Prompt); name != "" {
				state["da_employee_name"] = name
				daEmp = name
				progress = true
			}
		}
		if daAgenda == "" {
			if ag := prompt.ExtractAgenda(req.Prompt); ag != "" {
				state["da_agenda"] = ag
				daAgenda = ag
				progress = true
			}
		}
		if daStart == "" {
			if s, e := prompt.ExtractDateRange(req.Prompt); s != "" {
				state["da_start_date"] = s
				state["da_end_date"] = e
				daStart, daEnd = s, e
				progress = true
			}
		}
		// Optional client override from text
		if daClientID == "" {
			if c := prompt.ExtractClient(req.Prompt); c != "" {
				if cl, err := db.GetClientByName(c); err == nil && cl.ID > 0 {
					state["da_client_id"] = fmt.Sprintf("%d", cl.ID)
					daClientID = state["da_client_id"]
					progress = true
				}
			}
		}
		// Optional flag from text
		if daUnavailable == "" {
			if v := parseUnavailableFlag(req.Prompt); v == "0" || v == "1" {
				state["da_is_unavailable"] = v
				daUnavailable = v
				progress = true
			}
		}
		// Optional duration
		if daDur == "" {
			if n := prompt.ExtractDurationDays(req.Prompt); n > 0 {
				state["da_duration_days"] = fmt.Sprintf("%d", n)
				daDur = state["da_duration_days"]
				progress = true
			}
		}

		// Only suggest switching topics if we made no progress on collecting fields
		// and if we're not currently awaiting a direct answer to a previous question
		if !progress && state["da_last_step"] == "" && clsIntent != "" && clsIntent != state["intent"] && clsConf >= 0.75 {
			state["switch_topic_pending"] = "1"
			writeJSON(w, map[string]interface{}{
				"response": fmt.Sprintf("Sepertinya Anda ingin beralih ke topik '%s'. Ganti topik dan reset percakapan ini? (ya/tidak)", friendlyIntentName(clsIntent)),
				"step":     "switch_topic_confirm",
			})
			return
		}

		// Build required missing list (end_date optional; can be derived by duration)
		missing := []string{}
		if strings.TrimSpace(daEmp) == "" && daConfirmedID == "" {
			missing = append(missing, "employee_name")
		}
		if strings.TrimSpace(daAgenda) == "" {
			missing = append(missing, "agenda")
		}
		if strings.TrimSpace(daStart) == "" {
			missing = append(missing, "start_date")
		}

		// If we have start_date and duration but no end_date, compute it
		if daStart != "" && daEnd == "" && daDur != "" {
			if days, err := strconvAtoiSafe(daDur); err == nil && days > 0 {
				if sd, err := time.Parse("2006-01-02", daStart); err == nil {
					ed := sd.AddDate(0, 0, days-1)
					daEnd = ed.Format("2006-01-02")
					state["da_end_date"] = daEnd
				}
			}
		}

		if len(missing) > 0 {
			var step, message string
			switch missing[0] {
			case "employee_name":
				step = "ask_da_employee_name"
				message = "Penugasan untuk atas nama siapa? Sebutkan dengan format 'atas nama <Nama>'."
			case "agenda":
				step = "ask_da_agenda"
				message = "Apa agendanya untuk penugasan ini?"
			case "start_date":
				step = "ask_da_start_date"
				message = "Kapan tanggal mulai? Gunakan format YYYY-MM-DD. Jika rentang, sebutkan 'YYYY-MM-DD s/d YYYY-MM-DD'. Bila hanya durasi, tulis 'selama X hari' lalu tentukan tanggal mulai."
			}
			state["da_last_step"] = step
			writeJSON(w, map[string]interface{}{"response": message, "step": step, "missing": missing})
			return
		}

		// Validate employee existence (prefer confirmed ID if available)
		var emp models.Employee
		var err error
		if daConfirmedID != "" {
			if id, e := strconvAtoiSafe(daConfirmedID); e == nil && id > 0 {
				emp, err = db.GetEmployeeByID(id)
			}
		}
		if emp.ID == 0 {
			emp, err = db.GetEmployeeByName(daEmp)
		}
		if err != nil || emp.ID == 0 {
			// Try fuzzy candidate suggestion
			cand, sim, ferr := db.FindEmployeeByNameFuzzy(daEmp)
			if ferr == nil && sim >= fuzzyEmpMinSim && cand.ID > 0 {
				state["da_candidate_emp_name"] = cand.Name
				state["da_candidate_emp_id"] = fmt.Sprintf("%d", cand.ID)
				state["da_last_step"] = "confirm_da_employee_name"
				writeJSON(w, map[string]interface{}{
					"response": fmt.Sprintf("Apakah maksud Anda '%s'? (ya/tidak). Jika bukan, sebutkan nama lengkap yang dimaksud.", cand.Name),
					"step":     "confirm_da_employee_name",
					"missing":  []string{"employee_name"},
				})
				return
			}
			state["da_last_step"] = "ask_da_employee_name"
			writeJSON(w, map[string]interface{}{"response": "Nama pegawai tidak ditemukan. Mohon tuliskan nama persis sesuai data karyawan.", "step": "ask_da_employee_name", "missing": []string{"employee_name"}})
			return
		}

		// Finalize values
		if daEnd == "" {
			daEnd = daStart
		}
		isUnavail := 1
		if daUnavailable == "0" {
			isUnavail = 0
		}
		clientID := emp.ClientID
		if daClientID != "" {
			if id, e := strconvAtoiSafe(daClientID); e == nil && id > 0 {
				clientID = id
			}
		}
		// Agentic confirmation: ask user to confirm before performing DB write
		if state["agentic_pending"] != "1" {
			// set a short human-readable subject for confirmation
			subject := fmt.Sprintf("Buat penugasan untuk %s dengan agenda '%s' pada %s", emp.Name, daAgenda, daStart)
			if daEnd != "" && daEnd != daStart {
				subject = fmt.Sprintf("Buat penugasan untuk %s dengan agenda '%s' pada %s s/d %s", emp.Name, daAgenda, daStart, daEnd)
			}
			// Inline confirmation allows single-shot creation
			if yn := parseInlineConfirm(req.Prompt); yn == 1 {
				// proceed directly without prompting
			} else if yn == 0 {
				convState.Lock()
				delete(convState.m, userID)
				convState.Unlock()
				writeJSON(w, map[string]interface{}{"response": "Baik, pembatalan penugasan."})
				return
			} else {
				state["agentic_pending"] = "1"
				state["agentic_action"] = "create_duty"
				state["agentic_subject"] = subject
				state["da_last_step"] = "agentic_confirm"
				writeJSON(w, map[string]interface{}{"response": prompt.AgenticVerify(subject), "step": "agentic_confirm", "missing": []string{"confirmation"}})
				return
			}
		}

		// If we reach here, an agentic confirmation is pending; interpret user's reply
		if state["agentic_pending"] == "1" && state["agentic_action"] == "create_duty" {
			yn := parseInlineConfirm(req.Prompt)
			if yn == -1 {
				yn = parseYesNo(req.Prompt)
			}
			if yn == -1 {
				writeJSON(w, map[string]interface{}{"response": prompt.AgenticVerify(state["agentic_subject"]), "step": "agentic_confirm", "missing": []string{"confirmation"}})
				return
			}
			if yn == 0 {
				// cancel
				convState.Lock()
				delete(convState.m, userID)
				convState.Unlock()
				writeJSON(w, map[string]interface{}{"response": "Baik, pembatalan penugasan."})
				return
			}
			// yn == 1 -> proceed and clear agentic flags
			delete(state, "agentic_pending")
			delete(state, "agentic_action")
			delete(state, "agentic_subject")
		}

		if err := db.CreateDutyAssignment(emp.ID, sql.NullInt32{Int32: int32(clientID), Valid: true}, daAgenda, daStart, daEnd, isUnavail); err != nil {
			writeJSON(w, map[string]interface{}{"response": "Gagal membuat penugasan: " + err.Error()})
			return
		}

		resp := "Berhasil! Penugasan untuk " + emp.Name + " dengan agenda '" + daAgenda + "' pada " + daStart
		if daEnd != "" && daEnd != daStart {
			resp += " s/d " + daEnd
		}
		resp += " telah dibuat."
		convState.Lock()
		delete(convState.m, userID)
		convState.Unlock()
		writeJSON(w, map[string]interface{}{"response": resp, "step": "done", "missing": []string{}})
		return
	}

	// Detect explicit add-employee intent using the prompt parser
	isAddEmployee := (endpoint == "/api/employees")
	// If the parser explicitly matched add-employee, honor it and clear any pending switch-topic
	if isAddEmployee {
		delete(state, "switch_topic_pending")
	}

	if isAddEmployee || parserAdd || state["intent"] == "add_employee" {
		// remember current intent value (not used for switch-topic checks anymore)
		state["intent"] = "add_employee"

		// If classifier strongly says out_of_scope, protect the flow
		if clsIntent == "out_of_scope" && clsConf >= 0.7 {
			writeJSON(w, map[string]interface{}{
				"response": "Permintaan ini tampak di luar konteks 'Tambah karyawan'. Jika ingin tetap menambahkan karyawan, jawab salah satu field (nama, posisi, departemen, client). Untuk memulai topik baru ketik 'reset' atau gunakan 'ganti topik'.",
				"step":     "out_of_scope",
			})
			return
		}
		// Defer any topic-switch suggestions until after we process the user's input
		// and only if no progress is made. This prevents interruptions like when user
		// answers a field prompt (e.g., replying "Supervisor" to ask_posisi).

		// Contextual field assignment based on last step
		lastStep := state["last_step"]
		progress := false
		switch lastStep {
		case "ask_count":
			count := prompt.ExtractEmployeeCount(req.Prompt)
			if count == 0 {
				fmt.Sscanf(req.Prompt, "%d", &count)
			}
			if count > 0 {
				state["count"] = fmt.Sprintf("%d", count)
				progress = true
			}
		case "ask_nama":
			// Sanitize to ensure only the name is stored
			if extracted := prompt.ExtractEmployeeName(req.Prompt); extracted != "" {
				state["nama"] = extracted
				progress = true
			} else {
				state["nama"] = prompt.SanitizeName(strings.TrimSpace(req.Prompt))
				progress = true
			}
		case "ask_posisi":
			v := strings.TrimSpace(req.Prompt)
			if m := rePosisi.FindStringSubmatch(v); len(m) > 1 {
				v = strings.TrimSpace(m[1])
			}
			// If user replied with a number, map to suggestion list stored in state
			if idx, err := strconv.Atoi(v); err == nil && idx > 0 {
				if opts := state["posisi_opts"]; opts != "" {
					parts := strings.Split(opts, "|")
					if idx <= len(parts) {
						v = parts[idx-1]
					}
				}
			}
			state["posisi"] = v
			progress = true
		case "ask_dept":
			v := strings.TrimSpace(req.Prompt)
			if m := reDept.FindStringSubmatch(v); len(m) > 1 {
				v = strings.TrimSpace(m[1])
			}
			if idx, err := strconv.Atoi(v); err == nil && idx > 0 {
				if opts := state["departemen_opts"]; opts != "" {
					parts := strings.Split(opts, "|")
					if idx <= len(parts) {
						v = parts[idx-1]
					}
				}
			}
			state["departemen"] = v
			progress = true
		case "ask_client":
			v := strings.TrimSpace(req.Prompt)
			if m := reClient.FindStringSubmatch(v); len(m) > 1 {
				v = strings.TrimSpace(m[1])
			}
			if idx, err := strconv.Atoi(v); err == nil && idx > 0 {
				if opts := state["client_opts"]; opts != "" {
					parts := strings.Split(opts, "|")
					if idx <= len(parts) {
						v = parts[idx-1]
					}
				}
			}
			state["client"] = v
			progress = true
		default:
			// Only extract from prompt if not already present
			if state["count"] == "" {
				count := prompt.ExtractEmployeeCount(req.Prompt)
				if count > 0 {
					state["count"] = fmt.Sprintf("%d", count)
					progress = true
				} else {
					// assume single employee by default
					state["count"] = "1"
				}
			}
			if state["nama"] == "" {
				name := prompt.ExtractEmployeeName(req.Prompt)
				if name != "" {
					state["nama"] = name
					progress = true
				}
			}
			if state["posisi"] == "" {
				if p := prompt.ExtractPosition(req.Prompt); p != "" {
					state["posisi"] = p
					progress = true
				} else if strings.Contains(strings.ToLower(req.Prompt), "posisi") {
					state["posisi"] = strings.TrimSpace(req.Prompt)
					progress = true
				}
			}
			if state["departemen"] == "" {
				if d := prompt.ExtractDepartment(req.Prompt); d != "" {
					state["departemen"] = d
					progress = true
				} else if strings.Contains(strings.ToLower(req.Prompt), "departemen") {
					state["departemen"] = strings.TrimSpace(req.Prompt)
					progress = true
				}
			}
			if state["client"] == "" {
				if c := prompt.ExtractClient(req.Prompt); c != "" {
					state["client"] = c
					progress = true
				} else if strings.Contains(strings.ToLower(req.Prompt), "client") {
					state["client"] = strings.TrimSpace(req.Prompt)
					progress = true
				}
			}
		}

		// Opportunistically extract remaining fields even when answering a specific step
		if !progress {
			if state["posisi"] == "" {
				if p := prompt.ExtractPosition(req.Prompt); p != "" {
					state["posisi"] = p
					progress = true
				}
			}
			if state["departemen"] == "" {
				if d := prompt.ExtractDepartment(req.Prompt); d != "" {
					state["departemen"] = d
					progress = true
				}
			}
			if state["client"] == "" {
				if c := prompt.ExtractClient(req.Prompt); c != "" {
					state["client"] = c
					progress = true
				}
			}
			if state["nama"] == "" {
				if name := prompt.ExtractEmployeeName(req.Prompt); name != "" {
					state["nama"] = name
					progress = true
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

		// Only suggest switching topics if no progress was made this turn
		// and we are not currently waiting for the user's answer to a prompt (last_step)
		if !progress && state["last_step"] == "" && clsIntent != "" && clsIntent != state["intent"] && clsIntent != "out_of_scope" && clsConf >= 0.75 {
			state["switch_topic_pending"] = "1"
			writeJSON(w, map[string]interface{}{
				"response": fmt.Sprintf("Sepertinya Anda ingin beralih ke topik '%s'. Ganti topik dan reset percakapan ini? (ya/tidak)", friendlyIntentName(clsIntent)),
				"step":     "switch_topic_confirm",
			})
			return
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
				// suggest top positions
				if poss, err := db.GetAllPositions(); err == nil && len(poss) > 0 {
					max := 3
					if len(poss) < max {
						max = len(poss)
					}
					choices := make([]string, 0, max)
					labels := make([]string, 0, max)
					for i := 0; i < max; i++ {
						choices = append(choices, fmt.Sprintf("%d) %s", i+1, poss[i].Name))
						labels = append(labels, poss[i].Name)
					}
					state["posisi_opts"] = strings.Join(labels, "|")
					response = "Apa posisinya? Pilih nomor atau ketik nama. " + strings.Join(choices, ", ")
				} else {
					response = "Apa posisinya?"
				}
			case "departemen":
				step = "ask_dept"
				if deps, err := db.GetAllDepartments(); err == nil && len(deps) > 0 {
					max := 3
					if len(deps) < max {
						max = len(deps)
					}
					choices := make([]string, 0, max)
					labels := make([]string, 0, max)
					for i := 0; i < max; i++ {
						choices = append(choices, fmt.Sprintf("%d) %s", i+1, deps[i].Name))
						labels = append(labels, deps[i].Name)
					}
					state["departemen_opts"] = strings.Join(labels, "|")
					response = "Di departemen apa? Pilih nomor atau ketik nama. " + strings.Join(choices, ", ")
				} else {
					response = "Di departemen apa?"
				}
			case "client":
				step = "ask_client"
				if cls, err := db.GetAllClients(); err == nil && len(cls) > 0 {
					max := 3
					if len(cls) < max {
						max = len(cls)
					}
					choices := make([]string, 0, max)
					labels := make([]string, 0, max)
					for i := 0; i < max; i++ {
						choices = append(choices, fmt.Sprintf("%d) %s", i+1, cls[i].Name))
						labels = append(labels, cls[i].Name)
					}
					state["client_opts"] = strings.Join(labels, "|")
					response = "Untuk klien mana karyawan ini akan bekerja? Pilih nomor atau ketik nama. " + strings.Join(choices, ", ")
				} else {
					response = "Untuk klien mana karyawan ini akan bekerja?"
				}
			}
			state["last_step"] = step
			writeJSON(w, map[string]interface{}{"response": response, "step": step, "missing": missing})
			return
		}

		// All fields present, validate each before DB update
		// Validate department with strict-prefixed parsing first
		deptInput := state["departemen"]
		if m := reDept.FindStringSubmatch(deptInput); len(m) > 1 {
			deptInput = strings.TrimSpace(m[1])
		}
		deptName := prompt.NormalizeDepartmentName(deptInput)
		dept, derr := db.GetDepartmentByName(deptName)
		if derr != nil || dept.ID == 0 {
			// increment retry counter
			retryKey := "dept_retry"
			retries := 0
			if v := state[retryKey]; v != "" {
				if n, err := strconv.Atoi(v); err == nil {
					retries = n
				}
			}
			retries++
			state[retryKey] = fmt.Sprintf("%d", retries)
			state["departemen"] = "" // clear invalid
			state["last_step"] = "ask_dept"
			if retries >= 3 {
				// provide explicit help and require prefixed format
				writeJSON(w, map[string]interface{}{"response": "Departemen tidak ditemukan. Mohon jawab dengan format 'departemen: <Nama>'. Contoh: 'departemen: HR' atau 'departemen: Finance'. Jika perlu daftar departemen, ketik 'daftar departemen'.", "step": "ask_dept", "missing": []string{"departemen"}})
				return
			}
			writeJSON(w, map[string]interface{}{"response": "Departemen tidak ditemukan. Silakan jawab dengan nama departemen saja (misal: HR). Jika ingin, jawab dengan format 'departemen: <Nama>'.", "step": "ask_dept", "missing": []string{"departemen"}})
			return
		}

		// Validate position with strict-prefixed parsing first
		posInput := state["posisi"]
		if m := rePosisi.FindStringSubmatch(posInput); len(m) > 1 {
			posInput = strings.TrimSpace(m[1])
		}
		posName := prompt.NormalizePositionName(posInput)
		pos, perr := db.GetPositionByName(posName)
		if perr != nil || pos.ID == 0 {
			retryKey := "pos_retry"
			retries := 0
			if v := state[retryKey]; v != "" {
				if n, err := strconv.Atoi(v); err == nil {
					retries = n
				}
			}
			retries++
			state[retryKey] = fmt.Sprintf("%d", retries)
			state["posisi"] = "" // clear invalid
			state["last_step"] = "ask_posisi"
			if retries >= 3 {
				writeJSON(w, map[string]interface{}{"response": "Posisi tidak ditemukan. Mohon jawab dengan format 'posisi: <Nama>'. Contoh: 'posisi: Staff' atau 'posisi: Manajer'.", "step": "ask_posisi", "missing": []string{"posisi"}})
				return
			}
			writeJSON(w, map[string]interface{}{"response": "Posisi tidak ditemukan. Silakan jawab dengan nama posisi saja (misal: Staff). Anda juga bisa jawab dengan 'posisi: <Nama>'.", "step": "ask_posisi", "missing": []string{"posisi"}})
			return
		}

		// Validate client with strict-prefixed parsing first
		clientInput := state["client"]
		if m := reClient.FindStringSubmatch(clientInput); len(m) > 1 {
			clientInput = strings.TrimSpace(m[1])
		}
		client, cerr := db.GetClientByName(clientInput)
		if cerr != nil || client.ID == 0 {
			retryKey := "client_retry"
			retries := 0
			if v := state[retryKey]; v != "" {
				if n, err := strconv.Atoi(v); err == nil {
					retries = n
				}
			}
			retries++
			state[retryKey] = fmt.Sprintf("%d", retries)
			state["client"] = "" // clear invalid
			state["last_step"] = "ask_client"
			if retries >= 3 {
				writeJSON(w, map[string]interface{}{"response": "Klien tidak ditemukan. Mohon jawab dengan format 'client: <Nama>'. Contoh: 'client: PT Telkom'. Jika butuh daftar, ketik 'daftar klien'.", "step": "ask_client", "missing": []string{"client"}})
				return
			}
			writeJSON(w, map[string]interface{}{"response": "Klien tidak ditemukan. Silakan jawab dengan nama klien saja (misal: PT Contoso). Anda juga bisa jawab dengan 'client: <Nama>'.", "step": "ask_client", "missing": []string{"client"}})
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
		// Agentic confirmation before creating employee
		if state["agentic_pending"] != "1" {
			subject := fmt.Sprintf("Tambah karyawan %s sebagai %s di %s untuk klien %s", emp.Name, pos.Name, dept.Name, client.Name)
			// Inline confirmation allows single-shot add in the same prompt
			if yn := parseInlineConfirm(req.Prompt); yn == 1 {
				// proceed without asking again
			} else if yn == 0 {
				convState.Lock()
				delete(convState.m, userID)
				convState.Unlock()
				writeJSON(w, map[string]interface{}{"response": "Baik, pembatalan penambahan karyawan."})
				return
			} else {
				state["agentic_pending"] = "1"
				state["agentic_action"] = "create_employee"
				state["agentic_subject"] = subject
				state["last_step"] = "agentic_confirm"
				writeJSON(w, map[string]interface{}{"response": prompt.AgenticVerify(subject), "step": "agentic_confirm", "missing": []string{"confirmation"}})
				return
			}
		}

		// If agentic pending for create_employee, interpret answer
		if state["agentic_pending"] == "1" && state["agentic_action"] == "create_employee" {
			yn := parseInlineConfirm(req.Prompt)
			if yn == -1 {
				yn = parseYesNo(req.Prompt)
			}
			if yn == -1 {
				writeJSON(w, map[string]interface{}{"response": prompt.AgenticVerify(state["agentic_subject"]), "step": "agentic_confirm", "missing": []string{"confirmation"}})
				return
			}
			if yn == 0 {
				convState.Lock()
				delete(convState.m, userID)
				convState.Unlock()
				writeJSON(w, map[string]interface{}{"response": "Baik, pembatalan penambahan karyawan."})
				return
			}
			// yn == 1 -> proceed
			delete(state, "agentic_pending")
			delete(state, "agentic_action")
			delete(state, "agentic_subject")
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

	// Casual HR Q&A: route to OpenAI with Bahasa Indonesia system prompt
	response, err := llm.CallOpenAI(req.Prompt, llm.BahasaIndonesia)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	// If we had an existing intent and user pivoted to chat, clear state to avoid blocking next turn
	if state["intent"] != "" {
		convState.Lock()
		delete(convState.m, userID)
		convState.Unlock()
	}
	writeJSON(w, map[string]string{"response": response})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	// Ensure the assistant message is always generated by LLM when possible
	// We only rewrite the "response" field (string) via OpenAI; other fields (step, missing, etc.) are preserved.
	if m, ok := v.(map[string]interface{}); ok {
		if raw, ok := m["response"]; ok {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				// Heuristic: skip paraphrase for structured/data-heavy strings to avoid unintended changes
				colonCount := strings.Count(s, ":")
				semiCount := strings.Count(s, ";")
				commaCount := strings.Count(s, ",")
				// Treat long comma-separated enumerations as lists (e.g., daftar karyawan: A, B, C, ...)
				longCommaList := commaCount >= 3 // 4+ items typically means a list we should not paraphrase
				// Specific HR list patterns that we must preserve verbatim
				ls := strings.ToLower(s)
				posListPattern := (strings.Contains(ls, "posisi ") && strings.Contains(ls, " karyawan"))
				daftarKaryawanPattern := strings.Contains(ls, "daftar karyawan") || strings.Contains(ls, "daftar karyawan departemen") || strings.Contains(ls, "daftar karyawan untuk klien")
				looksLikeList := colonCount >= 2 || semiCount >= 1 || strings.Contains(s, "PT ") || longCommaList || posListPattern || daftarKaryawanPattern || (len(s) > 200 && commaCount >= 1)
				hasDates := strings.Contains(s, " s/d ") || strings.Contains(s, "YYYY-") || strings.Contains(s, "202")
				criticalPhrases := []string{
					"telah dibuat", "telah ditambahkan", "akan tersedia", "karyawan ini sudah ditugaskan ke perusahaan",
				}
				skip := looksLikeList || hasDates
				if !skip {
					for _, p := range criticalPhrases {
						if strings.Contains(strings.ToLower(s), strings.ToLower(p)) {
							skip = true
							break
						}
					}
				}
				if !skip {
					// Craft a conservative system prompt to preserve constraints and numbering
					sys := "Anda adalah asisten HR. Tugas Anda: reformulasikan pesan sistem di bawah ini menjadi jawaban yang natural, sopan, dan jelas dalam Bahasa Indonesia. Jangan ubah makna, angka, atau fakta. Pertahankan format penomoran seperti '1) ... 2) ...'. Jangan tambahkan informasi baru, hanya parafrase. Balas hanya dengan teks jawaban."
					if out, err := llm.CallOpenAIWithSystem(sys, s); err == nil && strings.TrimSpace(out) != "" {
						m["response"] = out
					}
				} else {
					// leave as-is
				}
			}
		}
		json.NewEncoder(w).Encode(m)
		return
	}
	json.NewEncoder(w).Encode(v)
}

// parseUnavailableFlag returns "1" if text implies unavailable, "0" if available, "" if not sure
func parseUnavailableFlag(s string) string {
	ls := strings.ToLower(s)
	if strings.Contains(ls, "tidak tersedia") || strings.Contains(ls, "unavailable") || strings.Contains(ls, "off") || strings.Contains(ls, "cuti") || strings.Contains(ls, "izin") {
		return "1"
	}
	if strings.Contains(ls, "tersedia") || strings.Contains(ls, "available") || strings.Contains(ls, "free") {
		return "0"
	}
	return ""
}

// parseYesNo interprets Indonesian yes/no answers: returns 1=yes, 0=no, -1=unknown
func parseYesNo(s string) int {
	ls := strings.ToLower(strings.TrimSpace(s))
	// Strict token match to avoid false negatives like "PT Garuda" matching "ga"
	reYes := regexp.MustCompile(`(?i)^\s*(ya|iya|y|yes|betul|benar|oke|ok|yup)\s*[.!]?\s*$`)
	reNo := regexp.MustCompile(`(?i)^\s*(tidak|nggak|ga|gak|bukan|no|n)\s*[.!]?\s*$`)
	switch {
	case reYes.MatchString(ls):
		return 1
	case reNo.MatchString(ls):
		return 0
	default:
		return -1
	}
}

// parseInlineConfirm scans inside a longer sentence for an explicit confirmation directive
// like "konfirmasi: ya" or "confirm: yes". Returns 1=yes, 0=no, -1=unknown.
func parseInlineConfirm(s string) int {
	ls := strings.ToLower(s)
	reYes := regexp.MustCompile(`(?i)\b(konfirmasi|confirm|konfirm)\s*[:\-]?\s*(ya|iya|y|yes|betul|benar|ok|oke|yup)\b`)
	reNo := regexp.MustCompile(`(?i)\b(konfirmasi|confirm|konfirm)\s*[:\-]?\s*(tidak|nggak|ga|gak|bukan|no|n)\b`)
	switch {
	case reYes.MatchString(ls):
		return 1
	case reNo.MatchString(ls):
		return 0
	default:
		return -1
	}
}

func strconvAtoiSafe(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// friendlyIntentName maps internal intent codes to user-facing Indonesian labels.
func friendlyIntentName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "add_employee":
		return "tambah karyawan"
	case "duty_assignment":
		return "penugasan"
	case "availability":
		return "ketersediaan"
	case "entity_query":
		return "data karyawan"
	case "payroll":
		return "payroll"
	case "general_chat":
		return "percakapan umum"
	case "out_of_scope":
		return "di luar cakupan"
	default:
		return code
	}
}

// parseDateLenient tries multiple common layouts so we accept YYYY-MM-DD and
// RFC3339-like timestamps returned by various DB drivers.
func parseDateLenient(s string) (time.Time, error) {
	layouts := []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05Z07:00"}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unparseable date: %s", s)
}

// formatDateDisplay returns a user-friendly date DD/MM/YYYY
func formatDateDisplay(t time.Time) string {
	return t.Format("02/01/2006")
}

// BuildDutyAssignment parses the prompt, validates data, and inserts a duty assignment.
func BuildDutyAssignment(userPrompt string) (string, []string, error) {
	// Extract fields
	employeeName := prompt.ExtractEmployeeName(userPrompt)
	agenda := prompt.ExtractAgenda(userPrompt)
	startDate, endDate := prompt.ExtractDateRange(userPrompt)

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
	// endDate can be empty (defaults handled in DB layer)
	if len(missing) > 0 {
		return "", missing, nil
	}

	// Lookup employee
	emp, err := db.GetEmployeeByName(employeeName)
	if err != nil || emp.ID == 0 {
		return "", []string{"employee_name"}, fmt.Errorf("employee not found: %s", employeeName)
	}

	// Use employee's client_id and mark as unavailable by default for agent flow
	clientID := emp.ClientID
	isUnavailable := 1
	if err := db.CreateDutyAssignment(emp.ID, sql.NullInt32{Int32: int32(clientID), Valid: true}, agenda, startDate, endDate, isUnavailable); err != nil {
		return "", nil, err
	}

	// Format dates for display if possible
	sdT, sdErr := parseDateLenient(startDate)
	edT, edErr := parseDateLenient(endDate)
	resp := "Berhasil! Penugasan untuk " + emp.Name + " dengan agenda '" + agenda + "' pada "
	if sdErr == nil {
		resp += formatDateDisplay(sdT)
	} else {
		resp += startDate
	}
	if endDate != "" {
		resp += " s/d "
		if edErr == nil {
			resp += formatDateDisplay(edT)
		} else {
			resp += endDate
		}
	}
	resp += " telah dibuat."
	return resp, nil, nil
}
