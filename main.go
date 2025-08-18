package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/handler"
)

// global CORS applied via cors.go middleware

func main() {
	// Load .env file if present
	_ = godotenv.Load()
	mux := http.NewServeMux()
	// Migration endpoint to seed all tables
	mux.HandleFunc("/api/migrate/all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		err := db.SeedAll()
		if err != nil {
			http.Error(w, "Failed to seed all tables: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("All tables seeded successfully"))
	})
	// Migration endpoint to seed employees
	mux.HandleFunc("/api/migrate/employees", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		err := db.SeedEmployees()
		if err != nil {
			http.Error(w, "Failed to seed employees: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Employees seeded successfully"))
	})
	// Initialize database connection
	db.InitDB()

	// LLM integration endpoint for prompt processing
	mux.HandleFunc("/api/llm", handler.HandleLLMPrompt)

	// API endpoint for prompt
	mux.HandleFunc("/api/prompt", handler.HandlePrompt)

	// Serve static files for SPA (frontend)
	spaDir := "./frontend" // Change if the SPA is elsewhere
	fs := http.FileServer(http.Dir(spaDir))
	mux.Handle("/", fs)

	// CRUD API endpoints for employees
	mux.HandleFunc("/api/employees", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				handler.GetEmployeeHandler(w, r)
			} else {
				handler.GetAllEmployeesHandler(w, r)
			}
		case http.MethodPost:
			handler.CreateEmployeeHandler(w, r)
		case http.MethodPut:
			handler.UpdateEmployeeHandler(w, r)
		case http.MethodDelete:
			handler.DeleteEmployeeHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// CRUD API endpoints for departments
	mux.HandleFunc("/api/departments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				handler.GetDepartmentHandler(w, r)
			} else {
				handler.GetAllDepartmentsHandler(w, r)
			}
		case http.MethodPost:
			handler.CreateDepartmentHandler(w, r)
		case http.MethodPut:
			handler.UpdateDepartmentHandler(w, r)
		case http.MethodDelete:
			handler.DeleteDepartmentHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// CRUD API endpoints for positions
	mux.HandleFunc("/api/positions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				handler.GetPositionHandler(w, r)
			} else {
				handler.GetAllPositionsHandler(w, r)
			}
		case http.MethodPost:
			handler.CreatePositionHandler(w, r)
		case http.MethodPut:
			handler.UpdatePositionHandler(w, r)
		case http.MethodDelete:
			handler.DeletePositionHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// CRUD API endpoints for clients
	mux.HandleFunc("/api/clients", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				handler.GetClientHandler(w, r)
			} else {
				handler.GetAllClientsHandler(w, r)
			}
		case http.MethodPost:
			handler.CreateClientHandler(w, r)
		case http.MethodPut:
			handler.UpdateClientHandler(w, r)
		case http.MethodDelete:
			handler.DeleteClientHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// CRUD API endpoints for projects
	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			id := r.URL.Query().Get("id")
			if id != "" {
				handler.GetProjectHandler(w, r)
			} else {
				handler.GetAllProjectsHandler(w, r)
			}
		case http.MethodPost:
			handler.CreateProjectHandler(w, r)
		case http.MethodPut:
			handler.UpdateProjectHandler(w, r)
		case http.MethodDelete:
			handler.DeleteProjectHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// CRUD API endpoints for employee_projects
	mux.HandleFunc("/api/employee_projects", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			employeeID := r.URL.Query().Get("employee_id")
			projectID := r.URL.Query().Get("project_id")
			if employeeID != "" && projectID != "" {
				handler.GetEmployeeProjectHandler(w, r)
			} else {
				handler.GetAllEmployeeProjectsHandler(w, r)
			}
		case http.MethodPost:
			handler.CreateEmployeeProjectHandler(w, r)
		case http.MethodPut:
			handler.UpdateEmployeeProjectHandler(w, r)
		case http.MethodDelete:
			handler.DeleteEmployeeProjectHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Duty assignments endpoints
	mux.HandleFunc("/api/duty_assignments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetDutyAssignmentsByEmployeeHandler(w, r)
		case http.MethodPost:
			handler.CreateDutyAssignmentHandler(w, r)
		case http.MethodDelete:
			handler.DeleteDutyAssignmentHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Admin endpoint to normalize existing employee names
	mux.HandleFunc("/api/migrate/normalize-employee-names", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := db.NormalizeEmployeeNames(); err != nil {
			http.Error(w, "Failed to normalize names: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Employee names normalized"))
	})

	// Admin endpoint to ensure duty_assignments table/constraints exist
	mux.HandleFunc("/api/migrate/duty_assignments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := db.EnsureDutyAssignments(); err != nil {
			http.Error(w, "Failed to create duty_assignments: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("duty_assignments ensured"))
	})

	// Admin endpoint to seed duty_assignments randomly
	mux.HandleFunc("/api/migrate/duty_assignments/seed", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		assigned, available, err := db.SeedDutyAssignmentsRandom(0.5)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, `{"error": "Failed to seed duty_assignments", "details": %q}`, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"assigned": %d, "available": %d}`, assigned, available)
	})

	// Availability and reports endpoints
	mux.HandleFunc("/api/availability", handler.GetAvailabilityHandler)
	mux.HandleFunc("/api/availability/summary", handler.GetAvailabilitySummaryHandler)
	mux.HandleFunc("/api/reports/client-visits", handler.GetClientVisitsHandler)
	mux.HandleFunc("/api/reports/employees-per-client", handler.GetEmployeesPerClientReport)
	mux.HandleFunc("/api/reports/unavailable", handler.GetUnavailableEmployees)
	mux.HandleFunc("/api/reports/reavailability", handler.GetReavailability)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	log.Printf("Server running on 127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, cors(mux)))
}
