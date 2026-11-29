package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"example.com/crud-example/internal/data"
)

type APIHandler struct {
	mux                *http.ServeMux
	employeeRepository data.EmployeeRepository
}

func NewAPIHandler(employeeRepository data.EmployeeRepository) *APIHandler {
	h := &APIHandler{
		mux:                http.NewServeMux(),
		employeeRepository: employeeRepository,
	}
	h.registerRoutes()
	return h
}

func (h *APIHandler) registerRoutes() {
	h.mux.HandleFunc("/employees", h.handleEmployees)
	h.mux.HandleFunc("/employees/{id}", h.handleGetEmployee)
}

func (h *APIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *APIHandler) handleEmployees(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleGetEmployees(w, r)
	case http.MethodPost:
		h.handlePostEmployee(w, r)
	default:
		h.handleError(w, r, http.StatusMethodNotAllowed, "Method "+r.Method+" is not supported")
	}
}

func (h *APIHandler) handleGetEmployees(w http.ResponseWriter, r *http.Request) {
	employees, err := h.employeeRepository.GetEmployees()
	if err != nil {
		log.Printf("handleEmployees: error in get call: %v", err)
		h.handleError(w, r, http.StatusInternalServerError, "Could not fetch employees")
		return
	}

	respData := []employeeListItem{}
	for _, employee := range employees {
		respData = append(respData, employeeListItem{
			ID:       strconv.Itoa(employee.ID),
			Name:     employee.Name,
			Age:      employee.Age,
			Position: employee.Position,
		})
	}
	h.writeSuccessJSON(w, respData)
}

func (h *APIHandler) handlePostEmployee(w http.ResponseWriter, r *http.Request) {
	reqData := createEmployeeRequest{}
	err := json.NewDecoder(r.Body).Decode(&reqData)
	if err != nil {
		log.Printf("handleEmployee: error in decode: %v", err)
		h.handleError(w, r, http.StatusBadRequest, "Invalid employee data")
		return
	}

	err = reqData.validate()
	if err != nil {
		log.Printf("handleEmployee: validation error: %v", err)
		h.handleError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	exists, err := h.employeeRepository.EmployeeExists(reqData.Name)
	if err != nil {
		log.Printf("handleEmployee: error in exists check: %v", err)
		h.handleError(w, r, http.StatusInternalServerError, "Failed to save employee")
		return
	}
	if exists {
		h.handleError(w, r, http.StatusConflict, "Employee with such name already exists")
		return
	}

	employee := data.Employee{
		Name:     reqData.Name,
		Age:      reqData.Age,
		Position: reqData.Position,
	}
	employeeID, err := h.employeeRepository.SaveEmployee(employee)
	if err != nil {
		log.Printf("handleEmployee: error in save call: %v", err)
		h.handleError(w, r, http.StatusInternalServerError, "Failed to save employee")
		return
	}

	respData := employeeResponse{
		ID:       strconv.Itoa(employeeID),
		Name:     employee.Name,
		Age:      employee.Age,
		Position: employee.Position,
	}
	h.writeSuccessJSON(w, respData)
}

func (h *APIHandler) handleGetEmployee(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		h.handleError(w, r, http.StatusBadRequest, "Invalid ID")
		return
	}

	employee, err := h.employeeRepository.GetEmployeeByID(id)
	if err != nil {
		log.Printf("handleGetEmployee: error in get call: %v", err)
		h.handleError(w, r, http.StatusInternalServerError, "Could not fetch employee")
		return
	}
	if employee == nil {
		h.handleError(w, r, http.StatusNotFound, "Employee not found")
		return
	}

	resData := employeeListItem{
		ID:       strconv.Itoa(employee.ID),
		Name:     employee.Name,
		Age:      employee.Age,
		Position: employee.Position,
	}
	h.writeSuccessJSON(w, resData)
}

func (h *APIHandler) handleError(w http.ResponseWriter, r *http.Request, statusCode int, msg string) {
	log.Printf("Error in API endpoint: path=%v, statusCode=%d, msg=%v\n", r.URL.Path, statusCode, msg)

	h.writeJSON(w, statusCode, apiError{Error: msg})
}

func (h *APIHandler) writeSuccessJSON(w http.ResponseWriter, v any) error {
	return h.writeJSON(w, 200, v)
}

func (h *APIHandler) writeJSON(w http.ResponseWriter, statusCode int, v any) error {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		log.Printf("Error writing JSON response: %v\n", err)
		return fmt.Errorf("writeJSON: %w", err)
	}

	return nil
}
