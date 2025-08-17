package prompt

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// SanitizeName trims trailing clauses so we only keep the person's name
func SanitizeName(s string) string {
	return cutAtDelims(strings.TrimSpace(s), []string{
		" sebagai", " di departemen", " pada departemen", " di ", " pada ",
		" untuk klien", " untuk client", " untuk ", " utk ",
		" posisi", " jabatan", ",", ".", " dan ", " dengan ",
		" akan", " akan ", " akan tersedia", " akan diassign", " akan di assign",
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
	// Support 'nama: <...>' pattern
	re0 := regexp.MustCompile(`(?i)nama\s*[:\-]\s*([A-Za-z .\-]+)`) // capture after 'nama:'
	if m := re0.FindStringSubmatch(p); len(m) > 1 {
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
	// Support 'karyawan <Nama>' or 'pegawai <Nama>'
	re3 := regexp.MustCompile(`(?i)(?:karyawan|pegawai)\s+([A-Za-z .\-]+)`) // capture after keyword
	if m := re3.FindStringSubmatch(p); len(m) > 1 {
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
	// Prefer a short, action-focused confirmation. If the subject looks like
	// an "Tambah karyawan" action, phrase it as a confirmation for adding
	// an employee to be clearer for users.
	lower := strings.ToLower(strings.TrimSpace(subject))
	if strings.HasPrefix(lower, "tambah karyawan") || strings.HasPrefix(lower, "tambah pegawai") {
		return "Konfirmasi menambahkan karyawan: '" + subject + "'? (ya/tidak)"
	}
	// Generic fallback
	return "Konfirmasi: '" + subject + "'? (ya/tidak)"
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

// ExtractDateRangeFuzzy parses Indonesian phrases like
// - "hari ini", "besok"
// - "20 agustus s/d 25 agustus" or "agustus 20 sampai 25 agustus"
// Returns dates in YYYY-MM-DD. Year defaults to current year.
func ExtractDateRangeFuzzy(s string, now time.Time) (string, string) {
	ls := strings.ToLower(s)
	// Relative
	if strings.Contains(ls, "hari ini") {
		return now.Format("2006-01-02"), ""
	}
	if strings.Contains(ls, "besok") {
		return now.AddDate(0, 0, 1).Format("2006-01-02"), ""
	}
	// Month maps (Indonesian and short forms)
	months := map[string]time.Month{
		"januari": time.January, "jan": time.January,
		"februari": time.February, "feb": time.February,
		"maret": time.March, "mar": time.March,
		"april": time.April, "apr": time.April,
		"mei":  time.May,
		"juni": time.June, "jun": time.June,
		"juli": time.July, "jul": time.July,
		"agustus": time.August, "agu": time.August, "ags": time.August,
		"september": time.September, "sep": time.September,
		"oktober": time.October, "okt": time.October,
		"november": time.November, "nov": time.November,
		"desember": time.December, "des": time.December,
	}
	// Patterns: "20 agustus" and "agustus 20"
	dm := regexp.MustCompile(`(?i)\b(\d{1,2})\s+([A-Za-z]+)\b`)
	md := regexp.MustCompile(`(?i)\b([A-Za-z]+)\s+(\d{1,2})\b`)
	// Range connectors
	rangeConn := regexp.MustCompile(`(?i)\b(s/d|sd|hingga|sampai|to|sampai tanggal)\b`)
	// Try to find two endpoints around a connector
	if loc := rangeConn.FindStringIndex(ls); loc != nil {
		left := strings.TrimSpace(ls[:loc[0]])
		right := strings.TrimSpace(ls[loc[1]:])
		var d1, d2 string
		if m := dm.FindStringSubmatch(left); len(m) == 3 {
			day := m[1]
			mon := strings.ToLower(m[2])
			if month, ok := months[mon]; ok {
				d1 = time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
			}
		} else if m := md.FindStringSubmatch(left); len(m) == 3 {
			mon := strings.ToLower(m[1])
			day := m[2]
			if month, ok := months[mon]; ok {
				d1 = time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
			}
		}
		if m := dm.FindStringSubmatch(right); len(m) == 3 {
			day := m[1]
			mon := strings.ToLower(m[2])
			if month, ok := months[mon]; ok {
				d2 = time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
			}
		} else if m := md.FindStringSubmatch(right); len(m) == 3 {
			mon := strings.ToLower(m[1])
			day := m[2]
			if month, ok := months[mon]; ok {
				d2 = time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
			}
		}
		if d1 != "" {
			return d1, d2
		}
	}
	// Single date mention
	if m := dm.FindStringSubmatch(ls); len(m) == 3 {
		day := m[1]
		mon := strings.ToLower(m[2])
		if month, ok := months[mon]; ok {
			return time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02"), ""
		}
	}
	if m := md.FindStringSubmatch(ls); len(m) == 3 {
		mon := strings.ToLower(m[1])
		day := m[2]
		if month, ok := months[mon]; ok {
			return time.Date(now.Year(), month, atoiSafe(day), 0, 0, 0, 0, time.UTC).Format("2006-01-02"), ""
		}
	}
	return "", ""
}

func atoiSafe(s string) int {
	var n int
	fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	return n
}

// ShouldTriggerEndpoint returns the endpoint name if the prompt matches, else empty string
func ShouldTriggerEndpoint(prompt string) string {
	lower := strings.ToLower(prompt)
	// Robust intent detection for add employee
	// Treat morphological variants and colloquial forms of "tambah" the same
	reAdd := regexp.MustCompile(`(?i)\b(tambah|tambahin|tambahkan|menambah|menambahkan|tambahkan|nambah|nambahin|add)\b`)
	if reAdd.MatchString(lower) && (strings.Contains(lower, "pegawai") || strings.Contains(lower, "karyawan") || strings.Contains(lower, "employee")) {
		return "/api/employees"
	}
	if strings.Contains(lower, "lihat") && strings.Contains(lower, "profil") {
		return "/api/employees"
	}
	// Availability intent (place BEFORE generic entity routes like departments/positions)
	if (strings.Contains(lower, "siapa") || strings.Contains(lower, "yang")) &&
		(strings.Contains(lower, "available") || strings.Contains(lower, "tersedia") || strings.Contains(lower, "bisa diassign") || strings.Contains(lower, "bisa di assign") || strings.Contains(lower, "free") || strings.Contains(lower, "kosong")) {
		return "/api/availability"
	}
	// Generic entities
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
	// Duty assignments intent (require action verb + duty word + temporal/agenda or name cue)
	hasDutyWord := strings.Contains(lower, "tugas") || strings.Contains(lower, "penugasan") || strings.Contains(lower, "onduty") || strings.Contains(lower, "on duty") || strings.Contains(lower, "duty")
	assignWord := regexp.MustCompile(`\bassign\b`)
	hasVerb := strings.Contains(lower, "buat") || strings.Contains(lower, "tambah") || strings.Contains(lower, "tandai") || strings.Contains(lower, "jadwalk") || strings.Contains(lower, "jadwal") || strings.Contains(lower, "mark") || assignWord.MatchString(lower)
	start, _ := ExtractDateRange(lower)
	hasTemporalOrAgenda := start != "" || strings.Contains(lower, "tanggal") || strings.Contains(lower, "s/d") || strings.Contains(lower, "hingga") || strings.Contains(lower, "sampai") || strings.Contains(lower, "mulai") || strings.Contains(lower, "agenda") || strings.Contains(lower, "tidak tersedia") || strings.Contains(lower, "unavailable") || strings.Contains(lower, "available") || strings.Contains(lower, "cuti") || strings.Contains(lower, "izin") || strings.Contains(lower, "hari ini") || strings.Contains(lower, "besok") || regexp.MustCompile(`(?i)\b(\d+)\s+hari\b`).MatchString(lower)
	hasNameCue := strings.Contains(lower, "atas nama") || strings.Contains(lower, "bernama")
	if hasDutyWord && hasVerb && (hasTemporalOrAgenda || hasNameCue) {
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

// ExtractAgenda tries to capture agenda after keywords
func ExtractAgenda(s string) string {
	re := regexp.MustCompile(`(?i)\b(agendanya|agenda|untuk|mengerjakan|task)\b\s*:?\s+([A-Za-z0-9 .\-]+)`) // enforce boundary and at least one space
	if m := re.FindStringSubmatch(s); len(m) > 2 {
		agenda := cutAtDelims(m[2], []string{",", ".", " di ", " pada ", " mulai ", " dari ", " s/d ", " sd ", " hingga ", " sampai "})
		agenda = strings.TrimSpace(agenda)
		if agenda != "" && agenda != "-" {
			return agenda
		}
	}
	return ""
}

// ExtractDurationDays finds patterns like "selama 3 hari" or "3 hari" and returns day count
func ExtractDurationDays(s string) int {
	re := regexp.MustCompile(`(?i)selama\s+(\d+)\s+hari`)
	if m := re.FindStringSubmatch(s); len(m) == 2 {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		if n > 0 {
			return n
		}
	}
	re2 := regexp.MustCompile(`(?i)\b(\d+)\s+hari\b`)
	if m := re2.FindStringSubmatch(s); len(m) == 2 {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		if n > 0 {
			return n
		}
	}
	return 0
}
