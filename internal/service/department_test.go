package service

import (
	"context"
	"testing"
	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/testutil"

	"github.com/stretchr/testify/require"
)

func TestDepartmentService_Create_InvalidName(t *testing.T) {
	svc := NewDepartmentService(testutil.NewTestLogger(), nil, nil)

	err := svc.Create(context.Background(), &model.Department{
		Name: "   ",
	})

	require.Equal(t, appErrors.ErrInvalidName, err)
}

func TestDepartmentService_Delete_ReassignMissingID(t *testing.T) {
	svc := NewDepartmentService(testutil.NewTestLogger(), nil, nil)

	err := svc.Delete(context.Background(), 1, "reassign", nil)

	require.Equal(t, appErrors.ErrInvalidRequest, err)
}

func TestDepartmentService_Update_TrimName(t *testing.T) {
	deptRepo := &fakeDepartmentRepo{
		updateFunc: func(id uint, name *string, parentID *uint) (*model.Department, error) {
			require.NotNil(t, name)
			require.Equal(t, "Backend", *name)
			return &model.Department{Name: *name}, nil
		},
	}

	svc := NewDepartmentService(testutil.NewTestLogger(), deptRepo, nil)

	name := " Backend "
	_, err := svc.Update(context.Background(), 1, &name, nil)

	require.NoError(t, err)
}
