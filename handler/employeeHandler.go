package handler

import (
	"encoding/json"
	"net/http"
	"webServiceAirPlus/model"
	"webServiceAirPlus/service"
)

type EmployeeHandler interface {
	Create(http.ResponseWriter, *http.Request)
}

type employeeHandler struct {
	employeeService service.EmployeeService
}

func NewEmployeeHandler(employeeService service.EmployeeService) EmployeeHandler {
	return &employeeHandler{employeeService: employeeService}
}

func (handler *employeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var employee model.Employee
	if err := json.NewDecoder(r.Body).Decode(&employee); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	err := handler.employeeService.CreateEmployee(&employee)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Employee created successfully"))
}
