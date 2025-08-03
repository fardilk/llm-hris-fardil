package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/fardilk/llm-hris-fardil/db"
	"github.com/fardilk/llm-hris-fardil/handler"
)

// CORS middleware to allow frontend access
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	// Load .env file if present
	_ = godotenv.Load()
	// Migration endpoint to seed all tables
	http.HandleFunc("/api/migrate/all", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))
	// Migration endpoint to seed employees
	http.HandleFunc("/api/migrate/employees", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))
	// Initialize database connection
	db.InitDB()

	// LLM integration endpoint for prompt processing
	http.HandleFunc("/api/llm", enableCORS(handler.HandleLLMPrompt))

	// API endpoint for prompt
	http.HandleFunc("/api/prompt", enableCORS(handler.HandlePrompt))

	// Serve static files for SPA (frontend)
	spaDir := "./frontend" // Change if the SPA is elsewhere
	fs := http.FileServer(http.Dir(spaDir))
	http.HandleFunc("/", enableCORS(fs.ServeHTTP))

	// CRUD API endpoints for employees
	http.HandleFunc("/api/employees", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	// CRUD API endpoints for departments
	http.HandleFunc("/api/departments", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	// CRUD API endpoints for positions
	http.HandleFunc("/api/positions", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	// CRUD API endpoints for clients
	http.HandleFunc("/api/clients", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	// CRUD API endpoints for projects
	http.HandleFunc("/api/projects", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	// CRUD API endpoints for employee_projects
	http.HandleFunc("/api/employee_projects", enableCORS(func(w http.ResponseWriter, r *http.Request) {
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
	}))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}


