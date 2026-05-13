package repository

import (
	"context"

	"gorm.io/gorm"

	"testing_hitalent/internal/model"
)

type EmployeeRepository interface {
	Create(ctx context.Context, employee *model.Employee) error
	GetByID(ctx context.Context, id uint) (*model.Employee, error)
	GetByDepartmentID(ctx context.Context, departmentID uint) ([]model.Employee, error)
	Delete(ctx context.Context, id uint) error
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{
		db: db,
	}
}

func (r *employeeRepository) Create(
	ctx context.Context,
	employee *model.Employee,
) error {
	return r.db.WithContext(ctx).
		Create(employee).
		Error
}

func (r *employeeRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Employee, error) {
	var employee model.Employee

	err := r.db.WithContext(ctx).
		First(&employee, id).
		Error

	if err != nil {
		return nil, err
	}

	return &employee, nil
}

func (r *employeeRepository) GetByDepartmentID(
	ctx context.Context,
	departmentID uint,
) ([]model.Employee, error) {
	var employees []model.Employee

	err := r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Order("full_name ASC").
		Find(&employees).
		Error

	if err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *employeeRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Delete(&model.Employee{}, id).
		Error
}
