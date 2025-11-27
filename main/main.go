package main

import (
	"log"
	"net/http"
	"webServiceAirPlus/config"
	"webServiceAirPlus/handler"
	"webServiceAirPlus/pkg/postgres"
	"webServiceAirPlus/repository"
	"webServiceAirPlus/service"
)

func main() {
	cfg := config.LoadConfig()

	pgConfig := postgres.Config{
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		User:     cfg.DB.Username,
		Password: cfg.DB.Password,
		DBName:   cfg.DB.Database,
		SSLMode:  cfg.DB.SSLMode,
	}

	db, err := postgres.InitDB(pgConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	defer postgres.Close(db)

	var employeeRepository repository.EmployeeRepository
	employeeRepo := repository.NewEmployeeRepository(db)
	employeeRepository = employeeRepo

	var employeeService service.EmployeeService
	employeeServ := service.NewEmployeeService(employeeRepository)
	employeeService = employeeServ

	var employeeHandler handler.EmployeeHandler
	employeeHand := handler.NewEmployeeHandler(employeeService)
	employeeHandler = employeeHand

	router := http.NewServeMux()
	router.HandleFunc("/employee", employeeHandler.Create)

	server := &http.Server{
		Addr:    ":" + cfg.HttpPort,
		Handler: router,
	}

	log.Printf("Server is running on port :%s", cfg.HttpPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Error starting server:", err)
	}

}
