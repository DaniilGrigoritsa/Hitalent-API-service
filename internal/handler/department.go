package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"testing_hitalent/internal/dto"
	appErrors "testing_hitalent/internal/errors"
	"testing_hitalent/internal/model"
	"testing_hitalent/internal/service"
)

type DepartmentHandler struct {
	service *service.DepartmentService
}

func NewDepartmentHandler(
	service *service.DepartmentService,
) *DepartmentHandler {
	return &DepartmentHandler{
		service: service,
	}
}

func (h *DepartmentHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req dto.CreateDepartmentRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	department := &model.Department{
		Name:     req.Name,
		ParentID: req.ParentID,
	}

	err = h.service.Create(
		r.Context(),
		department,
	)

	if err != nil {
		switch err {
		case appErrors.ErrInvalidName:
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case appErrors.ErrDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, toDepartmentResponse(department))
}

func (h *DepartmentHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := extractDepartmentID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	depth := 1

	if value := r.URL.Query().Get("depth"); value != "" {
		parsedDepth, err := strconv.Atoi(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid depth")
			return
		}

		depth = parsedDepth
	}

	includeEmployees := r.URL.Query().Get("include_employees") != "false"

	department, err := h.service.GetTree(
		r.Context(),
		id,
		depth,
		includeEmployees,
	)

	if err != nil {
		switch err {
		case appErrors.ErrDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		case appErrors.ErrDepthTooLarge:
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toDepartmentResponse(department),
	)
}

func (h *DepartmentHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := extractDepartmentID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	var req dto.UpdateDepartmentRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	department, err := h.service.Update(
		r.Context(),
		id,
		req.Name,
		req.ParentID,
	)

	if err != nil {
		switch err {
		case appErrors.ErrDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		case appErrors.ErrDepartmentCycle:
			writeError(w, http.StatusConflict, err.Error())
		case appErrors.ErrInvalidName:
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toDepartmentResponse(department),
	)
}

func (h *DepartmentHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := extractDepartmentID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	mode := r.URL.Query().Get("mode")

	var reassignTo *uint

	if mode == "reassign" {
		reassignStr := r.URL.Query().Get(
			"reassign_to_department_id",
		)

		if reassignStr == "" {
			writeError(w, http.StatusBadRequest, "invalid reassign_to_department_id")
			return
		}

		parsedID, err := strconv.ParseUint(reassignStr, 10, 64)

		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid department id")
			return
		}

		value := uint(parsedID)
		reassignTo = &value
	}

	err = h.service.Delete(r.Context(), id, mode, reassignTo)

	if err != nil {
		switch err {
		case appErrors.ErrDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		case appErrors.ErrReassignDepartmentNotFound:
			writeError(w, http.StatusNotFound, err.Error())
		case appErrors.ErrDepartmentCycle:
			writeError(w, http.StatusConflict, err.Error())
		case appErrors.ErrInvalidRequest:
			writeError(w, http.StatusBadRequest, "invalid department id")
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toDepartmentResponse(d *model.Department) dto.DepartmentResponse {
	if d == nil {
		return dto.DepartmentResponse{}
	}

	res := dto.DepartmentResponse{
		ID:        d.ID,
		Name:      d.Name,
		ParentID:  d.ParentID,
		CreatedAt: d.CreatedAt,
	}

	if len(d.Employees) > 0 {
		res.Employees = make([]dto.EmployeeResponse, 0, len(d.Employees))
		for _, e := range d.Employees {
			res.Employees = append(res.Employees, toEmployeeResponse(&e))
		}
	}

	if len(d.Children) > 0 {
		res.Children = make([]dto.DepartmentResponse, 0, len(d.Children))
		for i := range d.Children {
			child := toDepartmentResponse(&d.Children[i])
			res.Children = append(res.Children, child)
		}
	}

	return res
}
