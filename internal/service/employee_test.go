package service

import (
	"context"
	"testing"
	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/testutil"

	"github.com/stretchr/testify/require"
)

func TestEmployeeService_Create_Success(t *testing.T) {
	deptRepo := &fakeDepartmentRepo{
		existsFunc: func(id uint) (bool, error) {
			return true, nil
		},
	}

	empRepo := &fakeEmployeeRepo{
		createFunc: func(e *model.Employee) error {
			e.ID = 1
			return nil
		},
	}

	svc := NewEmployeeService(testutil.NewTestLogger(), deptRepo, empRepo)

	err := svc.Create(context.Background(), &model.Employee{
		DepartmentID: 1,
		FullName:     " John ",
		Position:     " Dev ",
	})

	require.NoError(t, err)
}

func TestEmployeeService_Create_DepartmentNotFound(t *testing.T) {
	deptRepo := &fakeDepartmentRepo{
		existsFunc: func(id uint) (bool, error) {
			return false, nil
		},
	}

	svc := NewEmployeeService(testutil.NewTestLogger(), deptRepo, nil)

	err := svc.Create(context.Background(), &model.Employee{
		DepartmentID: 1,
		FullName:     "John",
		Position:     "Dev",
	})

	require.Equal(t, appErrors.ErrDepartmentNotFound, err)
}
