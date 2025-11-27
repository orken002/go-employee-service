package repository

import (
	"database/sql"
	"webServiceAirPlus/model"
)

type EmployeeRepository interface {
	Save(employee *model.Employee) error
}

type employeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (repository *employeeRepository) Save(employee *model.Employee) error {
	query := `INSERT INTO employees (fio, phone, city) VALUES ($1, $2, $3) RETURNING id`
	return repository.db.QueryRow(query, employee.FIO, employee.Phone, employee.City).Scan(&employee.ID)
}
