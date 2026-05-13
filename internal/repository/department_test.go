package repository

import (
	"context"
	"errors"
	"testing"
	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/testutil"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDepartmentRepository_GetChildren(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	parent := model.Department{Name: "Root"}
	child1 := model.Department{Name: "A", ParentID: &parent.ID}
	child2 := model.Department{Name: "B", ParentID: &parent.ID}

	require.NoError(t, db.Create(&parent).Error)

	child1.ParentID = &parent.ID
	child2.ParentID = &parent.ID

	require.NoError(t, db.Create(&child1).Error)
	require.NoError(t, db.Create(&child2).Error)

	children, err := repo.GetChildren(ctx, parent.ID)
	require.NoError(t, err)

	require.Len(t, children, 2)
}

func TestDepartmentRepository_Create(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	dept := &model.Department{
		Name: "Backend",
	}

	err := repo.Create(ctx, dept)
	require.NoError(t, err)
	require.NotZero(t, dept.ID)

	var fromDB model.Department
	err = db.First(&fromDB, dept.ID).Error
	require.NoError(t, err)

	require.Equal(t, "Backend", fromDB.Name)
}

func TestDepartmentRepository_Update_MoveAndRename(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	root := model.Department{Name: "Root"}
	newParent := model.Department{Name: "NewParent"}

	require.NoError(t, db.Create(&root).Error)
	require.NoError(t, db.Create(&newParent).Error)

	name := "Updated"
	parentID := newParent.ID

	updated, err := repo.Update(
		ctx,
		root.ID,
		&name,
		&parentID,
	)

	require.NoError(t, err)
	require.Equal(t, "Updated", updated.Name)
	require.Equal(t, newParent.ID, *updated.ParentID)
}

func TestDepartmentRepository_Update_CycleDetected(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	a := model.Department{Name: "A"}
	b := model.Department{Name: "B"}

	require.NoError(t, db.Create(&a).Error)

	b.ParentID = &a.ID
	require.NoError(t, db.Create(&b).Error)

	parentID := b.ID

	_, err := repo.Update(
		ctx,
		a.ID,
		nil,
		&parentID,
	)

	require.Error(t, err)
	require.Equal(t, appErrors.ErrDepartmentCycle, err)
}

func TestDepartmentRepository_ReassignAndDelete(
	t *testing.T,
) {
	db := testutil.SetupTestDB(t)

	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	root := model.Department{
		Name: "Root",
	}

	target := model.Department{
		Name: "Target",
	}

	require.NoError(t, db.Create(&root).Error)
	require.NoError(t, db.Create(&target).Error)

	employee := model.Employee{
		DepartmentID: root.ID,
		FullName:     "John Doe",
		Position:     "Backend",
	}

	require.NoError(t, db.Create(&employee).Error)

	err := repo.ReassignAndDelete(
		ctx,
		root.ID,
		target.ID,
	)

	require.NoError(t, err)

	var updatedEmployee model.Employee

	err = db.First(&updatedEmployee, employee.ID).Error
	require.NoError(t, err)

	require.Equal(
		t,
		target.ID,
		updatedEmployee.DepartmentID,
	)

	var deleted model.Department

	err = db.First(&deleted, root.ID).Error

	require.Error(t, err)
	require.True(
		t,
		errors.Is(err, gorm.ErrRecordNotFound),
	)
}

func TestDepartmentRepository_Exists(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewDepartmentRepository(db)

	ctx := context.Background()

	dept := model.Department{Name: "Test"}
	require.NoError(t, db.Create(&dept).Error)

	exists, err := repo.Exists(ctx, dept.ID)
	require.NoError(t, err)
	require.True(t, exists)

	exists, err = repo.Exists(ctx, 99999)
	require.NoError(t, err)
	require.False(t, exists)
}
