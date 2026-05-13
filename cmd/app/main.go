package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"testing_hitalent/internal/config"
	"testing_hitalent/internal/handler"
	"testing_hitalent/internal/logger"
	"testing_hitalent/internal/middleware"
	"testing_hitalent/internal/repository"
	"testing_hitalent/internal/router"
	"testing_hitalent/internal/service"
)

func main() {
	cfg := config.Load()

	appLogger := logger.New()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	departmentRepo := repository.NewDepartmentRepository(db)
	employeeRepo := repository.NewEmployeeRepository(db)

	departmentService := service.NewDepartmentService(
		appLogger,
		departmentRepo,
		employeeRepo,
	)

	employeeService := service.NewEmployeeService(
		appLogger,
		departmentRepo,
		employeeRepo,
	)

	departmentHandler := handler.NewDepartmentHandler(departmentService)
	employeeHandler := handler.NewEmployeeHandler(employeeService)

	r := router.NewRouter(
		departmentHandler,
		employeeHandler,
	).Register()

	r = middleware.Recovery(appLogger)(r)
	r = middleware.Logging(appLogger)(r)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Println("server started on :" + cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {

			log.Fatal("server error:", err)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-stop

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("server shutdown failed:", err)
	}

	log.Println("server stopped gracefully")
}
