package repository

import (
	"context"

	"gorm.io/gorm"

	"testing_hitalent/internal/model"

	appErrors "testing_hitalent/internal/errors"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *model.Department) error
	GetByID(ctx context.Context, id uint) (*model.Department, error)
	GetChildren(ctx context.Context, parentID uint) ([]model.Department, error)
	Update(ctx context.Context, id uint, name *string, parentID *uint) (*model.Department, error)
	Delete(ctx context.Context, id uint) error
	ReassignAndDelete(ctx context.Context, departmentID uint, newDepartmentID uint) error
	Exists(ctx context.Context, id uint) (bool, error)
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{
		db: db,
	}
}

func (r *departmentRepository) Create(
	ctx context.Context,
	department *model.Department,
) error {
	return r.db.WithContext(ctx).
		Create(department).
		Error
}

func (r *departmentRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Department, error) {
	var department model.Department

	err := r.db.WithContext(ctx).
		First(&department, id).
		Error

	if err != nil {
		return nil, err
	}

	return &department, nil
}

func (r *departmentRepository) GetChildren(
	ctx context.Context,
	parentID uint,
) ([]model.Department, error) {
	var children []model.Department

	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("created_at ASC").
		Find(&children).
		Error

	if err != nil {
		return nil, err
	}

	return children, nil
}

func (r *departmentRepository) Update(
	ctx context.Context,
	id uint,
	name *string,
	parentID *uint,
) (*model.Department, error) {
	var updated model.Department

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var department model.Department

		if err := tx.Model(&model.Department{}).
			Select("id, name, parent_id, created_at").
			Where("id = ?", id).
			Scan(&department).Error; err != nil {
			return err
		}
		if department.ID == 0 {
			return appErrors.ErrDepartmentNotFound
		}

		if name != nil {
			department.Name = *name
		}

		if parentID != nil {
			if *parentID == id {
				return appErrors.ErrDepartmentCycle
			}

			var parentExists bool
			if err := tx.Model(&model.Department{}).
				Select("1").
				Where("id = ?", *parentID).
				Scan(&parentExists).Error; err != nil {
				return err
			}
			if !parentExists {
				return appErrors.ErrDepartmentNotFound
			}

			isChild, err := r.isDescendant(tx, *parentID, id)
			if err != nil {
				return err
			}

			if isChild {
				return appErrors.ErrDepartmentCycle
			}

			department.ParentID = parentID
		}

		if err := tx.Session(&gorm.Session{NewDB: true}).Save(&department).Error; err != nil {
			return err
		}

		updated = department
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (r *departmentRepository) Exists(
	ctx context.Context,
	id uint,
) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Department{}).
		Where("id = ?", id).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *departmentRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Delete(&model.Department{}, id).
		Error
}

func (r *departmentRepository) ReassignAndDelete(
	ctx context.Context,
	departmentID uint,
	newDepartmentID uint,
) error {
	if departmentID == newDepartmentID {
		return appErrors.ErrDepartmentCycle
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dept model.Department
		if err := tx.Model(&model.Department{}).
			Select("id, name, parent_id, created_at").
			Where("id = ?", departmentID).
			Scan(&dept).Error; err != nil {
			return err
		}
		if dept.ID == 0 {
			return appErrors.ErrDepartmentNotFound
		}

		var newDept model.Department
		if err := tx.Model(&model.Department{}).
			Select("id, name, parent_id, created_at").
			Where("id = ?", newDepartmentID).
			Scan(&newDept).Error; err != nil {
			return err
		}
		if newDept.ID == 0 {
			return appErrors.ErrReassignDepartmentNotFound
		}

		isChild, err := r.isDescendant(tx, newDepartmentID, departmentID)
		if err != nil {
			return err
		}
		if isChild {
			return appErrors.ErrDepartmentCycle
		}

		if err := tx.Model(&model.Employee{}).
			Where("department_id = ?", departmentID).
			Update("department_id", newDepartmentID).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.Department{}).
			Where("parent_id = ?", departmentID).
			Update("parent_id", newDepartmentID).Error; err != nil {
			return err
		}

		if err := tx.Delete(&model.Department{}, departmentID).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *departmentRepository) isDescendant(
	tx *gorm.DB,
	candidateID uint,
	targetID uint,
) (bool, error) {
	currentID := candidateID

	for {
		var parentID *uint

		err := tx.Model(&model.Department{}).
			Select("parent_id").
			Where("id = ?", currentID).
			Scan(&parentID).Error

		if err != nil {
			return false, err
		}

		if parentID == nil {
			return false, nil
		}

		if *parentID == targetID {
			return true, nil
		}

		currentID = *parentID
	}
}
