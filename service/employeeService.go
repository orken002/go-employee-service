package service

import (
	"errors"
	"strings"
	"webServiceAirPlus/model"
	"webServiceAirPlus/repository"
)

type EmployeeService interface {
	CreateEmployee(employee *model.Employee) error
}

type employeeService struct {
	employeeRepo repository.EmployeeRepository
}

func NewEmployeeService(employeeRepo repository.EmployeeRepository) EmployeeService {
	return &employeeService{employeeRepo: employeeRepo}
}

func (service *employeeService) CreateEmployee(employee *model.Employee) error {
	if employee.FIO == "" {
		return errors.New("employee fio cannot be empty")
	}

	employee.Phone = strings.ReplaceAll(employee.Phone, " ", "")

	return service.employeeRepo.Save(employee)
}
