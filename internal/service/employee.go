package service

import (
	"context"
	"log/slog"
	"strings"

	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/repository"
)

type EmployeeService struct {
	logger         *slog.Logger
	departmentRepo repository.DepartmentRepository
	employeeRepo   repository.EmployeeRepository
}

func NewEmployeeService(
	logger *slog.Logger,
	departmentRepo repository.DepartmentRepository,
	employeeRepo repository.EmployeeRepository,
) *EmployeeService {
	return &EmployeeService{
		logger:         logger,
		departmentRepo: departmentRepo,
		employeeRepo:   employeeRepo,
	}
}

func (s *EmployeeService) Create(
	ctx context.Context,
	employee *model.Employee,
) error {
	exists, err := s.departmentRepo.Exists(ctx, employee.DepartmentID)
	if err != nil {
		s.logger.Error("failed to check department existence",
			slog.Any("error", err),
			slog.Uint64("department_id", uint64(employee.DepartmentID)),
		)
		return err
	}

	if !exists {
		return appErrors.ErrDepartmentNotFound
	}

	employee.FullName = strings.TrimSpace(employee.FullName)
	employee.Position = strings.TrimSpace(employee.Position)

	if len(employee.FullName) == 0 ||
		len(employee.FullName) > 200 {

		return appErrors.ErrInvalidFullName
	}

	if len(employee.Position) == 0 ||
		len(employee.Position) > 200 {

		return appErrors.ErrInvalidPosition
	}

	if err := s.employeeRepo.Create(ctx, employee); err != nil {
		s.logger.Error("failed to create employee",
			slog.Any("error", err),
			slog.String("full_name", employee.FullName),
			slog.Uint64("department_id", uint64(employee.DepartmentID)),
		)
		return err
	}

	s.logger.Info("employee created",
		slog.Uint64("employee_id", uint64(employee.ID)),
		slog.Uint64("department_id", uint64(employee.DepartmentID)),
	)

	return nil
}
