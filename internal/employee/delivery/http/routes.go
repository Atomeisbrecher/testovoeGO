package api

import (
	"net/http"
	"testovoe/internal/employee"
)

func NewRouter(h employee.Handlers) *http.ServeMux {
	mux := http.NewServeMux()

	// Departments
	mux.HandleFunc("POST /departments/", h.CreateDepartment)
	mux.HandleFunc("GET /departments/{id}", h.GetDepartment)
	mux.HandleFunc("PATCH /departments/{id}", h.UpdateDepartment)
	mux.HandleFunc("DELETE /departments/{id}", h.DeleteDepartment)

	// Employees
	mux.HandleFunc("POST /departments/{id}/employees/", h.CreateEmployee)

	return mux
}
