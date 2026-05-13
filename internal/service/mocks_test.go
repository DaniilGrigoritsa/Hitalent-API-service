package service

import (
	"context"
	"testing_hitalent/internal/model"
)

type fakeDepartmentRepo struct {
	existsFunc      func(id uint) (bool, error)
	createFunc      func(d *model.Department) error
	getByIDFunc     func(id uint) (*model.Department, error)
	getChildrenFunc func(id uint) ([]model.Department, error)
	updateFunc      func(id uint, name *string, parentID *uint) (*model.Department, error)
	deleteFunc      func(id uint) error
	reassignFunc    func(id, newID uint) error
}

func (f *fakeDepartmentRepo) Exists(ctx context.Context, id uint) (bool, error) {
	return f.existsFunc(id)
}

func (f *fakeDepartmentRepo) Create(ctx context.Context, d *model.Department) error {
	return f.createFunc(d)
}

func (f *fakeDepartmentRepo) GetByID(ctx context.Context, id uint) (*model.Department, error) {
	return f.getByIDFunc(id)
}

func (f *fakeDepartmentRepo) GetChildren(ctx context.Context, id uint) ([]model.Department, error) {
	return f.getChildrenFunc(id)
}

func (f *fakeDepartmentRepo) Update(ctx context.Context, id uint, name *string, parentID *uint) (*model.Department, error) {
	return f.updateFunc(id, name, parentID)
}

func (f *fakeDepartmentRepo) Delete(ctx context.Context, id uint) error {
	return f.deleteFunc(id)
}

func (f *fakeDepartmentRepo) ReassignAndDelete(ctx context.Context, id, newID uint) error {
	return f.reassignFunc(id, newID)
}

type fakeEmployeeRepo struct {
	createFunc func(e *model.Employee) error
}

func (f *fakeEmployeeRepo) Create(ctx context.Context, e *model.Employee) error {
	return f.createFunc(e)
}

func (f *fakeEmployeeRepo) GetByDepartmentID(ctx context.Context, id uint) ([]model.Employee, error) {
	return nil, nil
}

func (f *fakeEmployeeRepo) GetByID(ctx context.Context, id uint) (*model.Employee, error) {
	return nil, nil
}

func (f *fakeEmployeeRepo) Delete(ctx context.Context, id uint) error {
	return nil
}
