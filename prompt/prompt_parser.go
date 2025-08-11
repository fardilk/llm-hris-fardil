package prompt

import (
	"fmt"
	"regexp"
	"strings"
)

// SanitizeName trims trailing clauses so we only keep the person's name
func SanitizeName(s string) string {
	return cutAtDelims(strings.TrimSpace(s), []string{
		" sebagai", " di departemen", " pada departemen", " di ", " pada ",
		" untuk klien", " untuk client", " untuk ", " utk ",
		" posisi", " jabatan", ",", ".", " dan ", " dengan ",
	})
}

// ExtractEmployeeName tries to extract a name from the prompt (simple heuristic)
func ExtractEmployeeName(p string) string {
	// Prefer explicit markers then sanitize
	re := regexp.MustCompile(`(?i)bernama\s+([A-Za-z .\-]+)`) // capture after "bernama"
	if m := re.FindStringSubmatch(p); len(m) > 1 {
		name := SanitizeName(m[1])
		if name != "" {
			return name
		}
	}
	re2 := regexp.MustCompile(`(?i)atas\s+nama\s+([A-Za-z .\-]+)`) // capture after "atas nama"
	if m := re2.FindStringSubmatch(p); len(m) > 1 {
		name := SanitizeName(m[1])
		if name != "" {
			return name
		}
	}
	// Fallback: if the prompt itself looks like just a name (1-3 tokens, no keywords)
	lower := strings.ToLower(p)
	if !strings.Contains(lower, "sebagai") && !strings.Contains(lower, "departemen") && !strings.Contains(lower, "posisi") && !strings.Contains(lower, "jabatan") && !strings.Contains(lower, "klien") {
		fields := strings.Fields(p)
		if len(fields) > 0 && len(fields) <= 3 {
			return strings.TrimSpace(p)
		}
	}
	return ""
}

// ExtractEmployeeCount tries to extract a count from the prompt (simple heuristic)
func ExtractEmployeeCount(prompt string) int {
	re := regexp.MustCompile(`(?i)(\d+) karyawan`)
	match := re.FindStringSubmatch(prompt)
	if len(match) > 1 {
		var n int
		_, err := fmt.Sscanf(match[1], "%d", &n)
		if err == nil {
			return n
		}
	}
	return 0
}

// Allowed verbs and objects for HRIS context
var allowedVerbs = []string{"tambah", "lihat", "update", "hapus", "assign", "profil", "proyek", "departemen", "posisi", "klien", "pegawai", "karyawan", "project", "department", "position", "client", "employee"}

// IsPromptRelevant checks if the prompt contains allowed HRIS keywords
func IsPromptRelevant(prompt string) bool {
	lower := strings.ToLower(prompt)
	for _, word := range allowedVerbs {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// BuildContext returns only non-sensitive, confirmed data for LLM context
func BuildContext(employeeNames []string, extraInfo map[string]string) string {
	ctx := "Pegawai: " + strings.Join(employeeNames, ", ")
	for k, v := range extraInfo {
		ctx += "\n" + k + ": " + v
	}
	return ctx
}

// AgenticVerify asks user for confirmation before answering
func AgenticVerify(subject string) string {
	return "Apakah Anda ingin melanjutkan dengan topik: '" + subject + "'? (ya/tidak)"
}

// ShouldTriggerEndpoint returns the endpoint name if the prompt matches, else empty string
func ShouldTriggerEndpoint(prompt string) string {
	lower := strings.ToLower(prompt)
	// Robust intent detection for add employee
	if (strings.Contains(lower, "tambah") || strings.Contains(lower, "menambah") || strings.Contains(lower, "menambahkan") || strings.Contains(lower, "add")) &&
		(strings.Contains(lower, "pegawai") || strings.Contains(lower, "karyawan") || strings.Contains(lower, "employee")) {
		return "/api/employees"
	}
	if strings.Contains(lower, "lihat") && strings.Contains(lower, "profil") {
		return "/api/employees"
	}
	if strings.Contains(lower, "proyek") || strings.Contains(lower, "project") {
		return "/api/projects"
	}
	if strings.Contains(lower, "departemen") || strings.Contains(lower, "department") {
		return "/api/departments"
	}
	if strings.Contains(lower, "posisi") || strings.Contains(lower, "position") {
		return "/api/positions"
	}
	if strings.Contains(lower, "klien") || strings.Contains(lower, "client") {
		return "/api/clients"
	}
	// New: detect duty assignments
	if (strings.Contains(lower, "tugas") || strings.Contains(lower, "penugasan") || strings.Contains(lower, "onduty") || strings.Contains(lower, "on duty") || strings.Contains(lower, "duty")) &&
		(strings.Contains(lower, "buat") || strings.Contains(lower, "tambah") || strings.Contains(lower, "assign")) {
		return "/api/duty_assignments"
	}
	return ""
}

// cutAtDelims trims the string at the first occurrence of any delimiter (case-insensitive)
func cutAtDelims(s string, delims []string) string {
	ls := strings.ToLower(s)
	cut := len(s)
	for _, d := range delims {
		if idx := strings.Index(ls, d); idx >= 0 && idx < cut {
			cut = idx
		}
	}
	return strings.TrimSpace(s[:cut])
}

// ExtractPosition tries to extract a position (jabatan/posisi)
func ExtractPosition(s string) string {
	re := regexp.MustCompile(`(?i)(?:sebagai|posisi|jabatan)\s+([A-Za-z0-9 .\-]+)`)
	if m := re.FindStringSubmatch(s); len(m) > 1 {
		val := cutAtDelims(m[1], []string{" di departemen", " pada departemen", ",", "."})
		return strings.TrimSpace(val)
	}
	return ""
}

// ExtractDepartment tries to extract a department name
func ExtractDepartment(s string) string {
	re := regexp.MustCompile(`(?i)(?:di|pada)\s+departemen\s+([A-Za-z0-9 .\-]+)`)
	if m := re.FindStringSubmatch(s); len(m) > 1 {
		val := cutAtDelims(m[1], []string{" untuk klien", " untuk client", " untuk ", " utk ", ",", "."})
		return strings.TrimSpace(val)
	}
	re2 := regexp.MustCompile(`(?i)departemen\s+([A-Za-z0-9 .\-]+)`)
	if m := re2.FindStringSubmatch(s); len(m) > 1 {
		val := cutAtDelims(m[1], []string{" untuk klien", " untuk client", " untuk ", " utk ", ",", "."})
		return strings.TrimSpace(val)
	}
	return ""
}

// ExtractClient tries to extract a client name
func ExtractClient(s string) string {
	re := regexp.MustCompile(`(?i)(?:untuk|pada)\s+(?:klien|client)\s+([A-Za-z0-9 .\-]+)`)
	if m := re.FindStringSubmatch(s); len(m) > 1 {
		val := cutAtDelims(m[1], []string{",", "."})
		return strings.TrimSpace(val)
	}
	return ""
}

// NormalizeDepartmentName maps variants/synonyms to seeded names
func NormalizeDepartmentName(s string) string {
	n := strings.TrimSpace(strings.ToLower(s))
	n = strings.Trim(n, "., ")
	switch n {
	case "hr", "human resource", "human resources", "sdm", "sumber daya manusia":
		return "HR"
	case "it", "ti", "teknologi informasi", "information technology":
		return "IT"
	case "finance", "keuangan":
		return "Finance"
	case "marketing", "pemasaran":
		return "Marketing"
	case "operations", "operasional", "operation":
		return "Operations"
	default:
		// Fall back to original trimmed input
		return strings.TrimSpace(s)
	}
}

// NormalizePositionName maps variants/synonyms to seeded names
func NormalizePositionName(s string) string {
	n := strings.TrimSpace(strings.ToLower(s))
	n = strings.Trim(n, "., ")
	switch n {
	case "manager", "manajer":
		return "Manager"
	case "staff", "staf":
		return "Staff"
	case "supervisor":
		return "Supervisor"
	case "analyst", "analis":
		return "Analyst"
	case "director", "direktur":
		return "Director"
	default:
		return strings.TrimSpace(s)
	}
}

// ExtractDateRange finds simple "dd-mm-yyyy s/d dd-mm-yyyy" or "yyyy-mm-dd" patterns.
func ExtractDateRange(s string) (string, string) {
	re1 := regexp.MustCompile(`(?i)(\d{4}-\d{2}-\d{2})\s*(?:s/d|sd|hingga|sampai|to|-)\s*(\d{4}-\d{2}-\d{2})`)
	if m := re1.FindStringSubmatch(s); len(m) == 3 {
		return m[1], m[2]
	}
	re2 := regexp.MustCompile(`(?i)(\d{4}-\d{2}-\d{2})`)
	if m := re2.FindStringSubmatch(s); len(m) == 2 {
		return m[1], ""
	}
	return "", ""
}

// ExtractAgenda tries to capture agenda after keywords
func ExtractAgenda(s string) string {
	re := regexp.MustCompile(`(?i)(agenda|untuk|mengerjakan|task)\s*:?\s*([A-Za-z0-9 .\-]+)`) // simple heuristic
	if m := re.FindStringSubmatch(s); len(m) > 2 {
		agenda := cutAtDelims(m[2], []string{",", ".", " di ", " pada ", " mulai ", " dari ", " s/d ", " sd ", " hingga ", " sampai "})
		agenda = strings.TrimSpace(agenda)
		if agenda != "" && agenda != "-" {
			return agenda
		}
	}
	return ""
}
