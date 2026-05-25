package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testovoe/internal/employee"
	"testovoe/pkg/httpErrors"
	"time"
)

//Использовать net/http

type Handlers struct {
	uc employee.UseCase
}

func NewHandlers(uc employee.UseCase) *Handlers {
	return &Handlers{uc: uc}
}

// CreateDepartment - POST /departments/
func (h *Handlers) CreateDepartment(w http.ResponseWriter, r *http.Request) {

	//Body:
	var req struct {
		Name     string `json:"name"`
		ParentID *uint  `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	//Response: созданное подразделение
	dept, err := h.uc.CreateDepartment(req.Name, req.ParentID)

	if err != nil {
		switch {
		case errors.Is(err, httpErrors.ErrParentDepartmentNotFound):
			http.Error(w, err.Error(), http.StatusNotFound) // 404
		case errors.Is(err, httpErrors.ErrDepartmentNameConflict):
			http.Error(w, err.Error(), http.StatusConflict) // 409
		case errors.Is(err, httpErrors.BadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, httpErrors.InternalServerError.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dept)
}

func (h *Handlers) GetDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	query := r.URL.Query()

	depth := 1
	if d, err := strconv.Atoi(query.Get("depth")); err == nil && d > 0 {
		depth = d
	}
	if depth > 5 {
		depth = 5
	}

	includeEmployees := true
	if val := query.Get("include_employees"); val == "false" {
		includeEmployees = false
	}

	dept, err := h.uc.GetDepartment(uint(id), depth, includeEmployees)
	if err != nil {
		http.Error(w, "Department not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dept)
}

// UpdateDepartment - PATCH /departments/{id}
func (h *Handlers) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	//Body:
	var req struct {
		Name     *string `json:"name"`
		ParentID *uint   `json:"parent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	updatedDept, err := h.uc.UpdateDepartment(uint(id), req.Name, req.ParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Response: обновлённое подразделение
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 200 OK вместо 204
	json.NewEncoder(w).Encode(updatedDept)
}

// DeleteDepartment - DELETE /departments/{id}
func (h *Handlers) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	if err := h.uc.DeleteDepartment(uint(id)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//Response: 204 No Content (или json-статус)
	w.WriteHeader(http.StatusNoContent)
}

// CreateEmployee - POST /departments/{id}/employees/
func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	deptIDStr := r.PathValue("id")
	deptID, _ := strconv.Atoi(deptIDStr)

	//Body
	var req struct {
		FullName string  `json:"full_name"`
		Position string  `json:"position"`
		HiredAt  *string `json:"hired_at"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	var hiredAtTime *time.Time
	if req.HiredAt != nil && *req.HiredAt != "" {
		t, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			http.Error(w, "Invalid date format, use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		hiredAtTime = &t
	}

	//Response: созданный сотрудник
	employee, err := h.uc.AddEmployee(uint(deptID), req.FullName, req.Position, hiredAtTime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(employee)
}
