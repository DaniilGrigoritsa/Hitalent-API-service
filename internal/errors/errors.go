package errors

import "errors"

var (
	ErrDepartmentNotFound         = errors.New("department not found")
	ErrEmployeeNotFound           = errors.New("employee not found")
	ErrDepartmentCycle            = errors.New("department cycle detected")
	ErrInvalidName                = errors.New("invalid name")
	ErrInvalidPosition            = errors.New("invalid position")
	ErrInvalidFullName            = errors.New("invalid full name")
	ErrDepthTooLarge              = errors.New("depth cannot exceed 5")
	ErrReassignDepartmentNotFound = errors.New("reassign department not found")
	ErrInvalidRequest             = errors.New("invalid request")
)
