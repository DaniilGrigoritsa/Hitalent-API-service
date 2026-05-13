package service

import (
	"context"
	"log/slog"
	"strings"

	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/repository"
)

type DepartmentService struct {
	logger         *slog.Logger
	departmentRepo repository.DepartmentRepository
	employeeRepo   repository.EmployeeRepository
}

func NewDepartmentService(
	logger *slog.Logger,
	departmentRepo repository.DepartmentRepository,
	employeeRepo repository.EmployeeRepository,
) *DepartmentService {
	return &DepartmentService{
		logger:         logger,
		departmentRepo: departmentRepo,
		employeeRepo:   employeeRepo,
	}
}

func (s *DepartmentService) Create(
	ctx context.Context,
	department *model.Department,
) error {
	department.Name = strings.TrimSpace(department.Name)

	if len(department.Name) == 0 || len(department.Name) > 200 {
		return appErrors.ErrInvalidName
	}

	if department.ParentID != nil {
		exists, err := s.departmentRepo.Exists(ctx, *department.ParentID)
		if err != nil {
			s.logger.Error("failed to check parent department existence",
				slog.Any("error", err),
				slog.Uint64("parent_id", uint64(*department.ParentID)),
			)
			return err
		}

		if !exists {
			return appErrors.ErrDepartmentNotFound
		}
	}

	if err := s.departmentRepo.Create(ctx, department); err != nil {
		s.logger.Error("failed to create department",
			slog.Any("error", err),
			slog.String("name", department.Name),
			slog.Any("parent_id", department.ParentID),
		)
		return err
	}

	s.logger.Info("department created",
		slog.Uint64("department_id", uint64(department.ID)),
		slog.String("name", department.Name),
	)

	return nil
}

func (s *DepartmentService) GetTree(
	ctx context.Context,
	id uint,
	depth int,
	includeEmployees bool,
) (*model.Department, error) {
	if depth > 5 {
		return nil, appErrors.ErrDepthTooLarge
	}

	return s.buildTree(ctx, id, depth, includeEmployees)
}

func (s *DepartmentService) buildTree(
	ctx context.Context,
	id uint,
	depth int,
	includeEmployees bool,
) (*model.Department, error) {
	department, err := s.departmentRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("department not found",
			slog.Uint64("department_id", uint64(id)),
			slog.Any("error", err),
		)
		return nil, appErrors.ErrDepartmentNotFound
	}

	if includeEmployees {
		employees, err := s.employeeRepo.GetByDepartmentID(ctx, id)
		if err != nil {
			s.logger.Error("failed to load employees for department",
				slog.Uint64("department_id", uint64(id)),
				slog.Any("error", err),
			)
			return nil, err
		}

		department.Employees = employees
	}

	if depth <= 0 {
		return department, nil
	}

	children, err := s.departmentRepo.GetChildren(ctx, id)
	if err != nil {
		s.logger.Error("failed to load children for department",
			slog.Uint64("department_id", uint64(id)),
			slog.Any("error", err),
		)
		return nil, err
	}

	for i := range children {
		childTree, err := s.buildTree(
			ctx,
			children[i].ID,
			depth-1,
			includeEmployees,
		)

		if err != nil {
			return nil, err
		}

		department.Children = append(
			department.Children,
			*childTree,
		)
	}

	return department, nil
}

func (s *DepartmentService) Update(
	ctx context.Context,
	id uint,
	name *string,
	parentID *uint,
) (*model.Department, error) {
	if name != nil {
		trimmed := strings.TrimSpace(*name)

		if len(trimmed) == 0 || len(trimmed) > 200 {
			return nil, appErrors.ErrInvalidName
		}

		*name = trimmed
	}

	department, err := s.departmentRepo.Update(ctx, id, name, parentID)
	if err != nil {
		s.logger.Error("failed to update department",
			slog.Uint64("department_id", uint64(id)),
			slog.Any("error", err),
		)
		return nil, err
	}

	s.logger.Info("department updated",
		slog.Uint64("department_id", uint64(id)),
	)

	return department, nil
}

func (s *DepartmentService) Delete(ctx context.Context, id uint, mode string, reassignTo *uint) error {
	switch mode {
	case "cascade":
		err := s.departmentRepo.Delete(ctx, id)
		if err != nil {
			s.logger.Error("cascade delete failed",
				slog.Any("error", err),
				slog.Uint64("department_id", uint64(id)),
			)
			return err
		}

		return nil
	case "reassign":
		if reassignTo == nil {
			return appErrors.ErrInvalidRequest
		}

		err := s.departmentRepo.ReassignAndDelete(ctx, id, *reassignTo)
		if err != nil {
			s.logger.Error("reassign delete failed",
				slog.Any("error", err),
				slog.Uint64("department_id", uint64(id)),
				slog.Uint64("reassign_to", uint64(*reassignTo)),
			)
			return err
		}

		return nil
	default:
		return appErrors.ErrInvalidRequest
	}
}
