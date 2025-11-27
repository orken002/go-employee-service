package service

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
	"webServiceAirPlus/mocks"
	"webServiceAirPlus/model"
)

func TestEmployeeCreate(test *testing.T) {
	mockRepo := new(mocks.EmployeeRepository)

	service := NewEmployeeService(mockRepo)

	test.Run("Success", func(t *testing.T) {
		inputEmp := &model.Employee{1, "Dauken Orken", "870558552002", "Almaty"}
		mockRepo.On("Save", mock.MatchedBy(func(e *model.Employee) bool {
			return e.FIO == "Dauken Orken" && e.Phone == "870558552002"
		})).Return(nil).Once()

		err := service.CreateEmployee(inputEmp)

		assert.NoError(t, err)
	})

	test.Run("Validation Error", func(t *testing.T) {
		inputEmp := &model.Employee{2, "", "87058552002", "Almaty"}
		err := service.CreateEmployee(inputEmp)

		assert.Error(t, err)
		assert.Equal(t, "ФИО не может быть пустым", err.Error())
	})

}
