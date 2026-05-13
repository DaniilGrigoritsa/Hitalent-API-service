package handler

import (
	"encoding/json"
	"net/http"

	"testing_hitalent/internal/dto"
	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/service"
)

type EmployeeHandler struct {
	service *service.EmployeeService
}

func NewEmployeeHandler(
	service *service.EmployeeService,
) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
	}
}

func (h *EmployeeHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	departmentID, err := extractDepartmentID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	var req dto.CreateEmployeeRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	employee := &model.Employee{
		DepartmentID: departmentID,
		FullName:     req.FullName,
		Position:     req.Position,
		HiredAt:      req.HiredAt,
	}

	err = h.service.Create(r.Context(), employee)

	if err != nil {
		switch err {
		case appErrors.ErrDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		case appErrors.ErrInvalidFullName, appErrors.ErrInvalidPosition:
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, toEmployeeResponse(employee))
}

func toEmployeeResponse(e *model.Employee) dto.EmployeeResponse {
	if e == nil {
		return dto.EmployeeResponse{}
	}

	return dto.EmployeeResponse{
		ID:           e.ID,
		DepartmentID: e.DepartmentID,
		FullName:     e.FullName,
		Position:     e.Position,
		HiredAt:      e.HiredAt,
		CreatedAt:    e.CreatedAt,
	}
}
