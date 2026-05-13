package repository

import (
	"context"
	"errors"
	"testing"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/testutil"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestEmployeeRepository_Create(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewEmployeeRepository(db)

	ctx := context.Background()

	dept := model.Department{Name: "Backend"}
	require.NoError(t, db.Create(&dept).Error)

	emp := &model.Employee{
		FullName:     "John Doe",
		Position:     "Backend Engineer",
		DepartmentID: dept.ID,
	}

	err := repo.Create(ctx, emp)
	require.NoError(t, err)
	require.NotZero(t, emp.ID)

	var fromDB model.Employee
	err = db.First(&fromDB, emp.ID).Error
	require.NoError(t, err)

	require.Equal(t, "John Doe", fromDB.FullName)
	require.Equal(t, dept.ID, fromDB.DepartmentID)
}

func TestEmployeeRepository_GetByDepartmentID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewEmployeeRepository(db)

	ctx := context.Background()

	dept := model.Department{Name: "Backend"}
	require.NoError(t, db.Create(&dept).Error)

	emp1 := model.Employee{
		FullName:     "Alice",
		Position:     "Dev",
		DepartmentID: dept.ID,
	}

	emp2 := model.Employee{
		FullName:     "Bob",
		Position:     "Dev",
		DepartmentID: dept.ID,
	}

	require.NoError(t, db.Create(&emp1).Error)
	require.NoError(t, db.Create(&emp2).Error)

	employees, err := repo.GetByDepartmentID(ctx, dept.ID)
	require.NoError(t, err)

	require.Len(t, employees, 2)

	require.Equal(t, "Alice", employees[0].FullName)
	require.Equal(t, "Bob", employees[1].FullName)
}

func TestEmployeeRepository_Delete(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewEmployeeRepository(db)

	ctx := context.Background()

	dept := model.Department{Name: "Backend"}
	require.NoError(t, db.Create(&dept).Error)

	emp := model.Employee{
		FullName:     "John",
		Position:     "Dev",
		DepartmentID: dept.ID,
	}

	require.NoError(t, db.Create(&emp).Error)

	err := repo.Delete(ctx, emp.ID)
	require.NoError(t, err)

	var fromDB model.Employee
	err = db.First(&fromDB, emp.ID).Error

	require.Error(t, err)
	require.True(t, errors.Is(err, gorm.ErrRecordNotFound))
}
