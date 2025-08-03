package prompt

import (
	"fmt"
	"regexp"
	"strings"
)

// ExtractEmployeeName tries to extract a name from the prompt (simple heuristic)
func ExtractEmployeeName(prompt string) string {
	// Example: "Tambah karyawan bernama Budi" or "atas nama Budi"
	re := regexp.MustCompile(`(?i)bernama ([A-Za-z ]+)`)
	match := re.FindStringSubmatch(prompt)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	re2 := regexp.MustCompile(`(?i)atas nama ([A-Za-z ]+)`)
	match2 := re2.FindStringSubmatch(prompt)
	if len(match2) > 1 {
		return strings.TrimSpace(match2[1])
	}
	// Fallback: if prompt is just a name
	if len(strings.Fields(prompt)) == 1 {
		return strings.TrimSpace(prompt)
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
	return ""
}
