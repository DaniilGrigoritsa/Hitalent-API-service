package router

import (
	"net/http"
	"strings"

	"testing_hitalent/internal/handler"
)

type Router struct {
	departmentHandler *handler.DepartmentHandler
	employeeHandler   *handler.EmployeeHandler
}

func NewRouter(
	departmentHandler *handler.DepartmentHandler,
	employeeHandler *handler.EmployeeHandler,
) *Router {
	return &Router{
		departmentHandler: departmentHandler,
		employeeHandler:   employeeHandler,
	}
}

func (rt *Router) Register() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/departments/",
		rt.handleDepartments,
	)

	return mux
}

func (rt *Router) handleDepartments(
	w http.ResponseWriter,
	r *http.Request,
) {
	path := strings.TrimPrefix(r.URL.Path, "/departments/")

	parts := strings.Split(strings.Trim(path, "/"), "/")

	/*
		/departments/
	*/

	if path == "" {
		if r.Method == http.MethodPost {
			rt.departmentHandler.Create(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}

	/*
		/departments/1
	*/

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			rt.departmentHandler.Get(w, r)
		case http.MethodPatch:
			rt.departmentHandler.Update(w, r)
		case http.MethodDelete:
			rt.departmentHandler.Delete(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	/*
		/departments/1/employees
	*/

	if len(parts) == 2 && parts[1] == "employees" {
		switch r.Method {
		case http.MethodPost:
			rt.employeeHandler.Create(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	http.NotFound(w, r)
}
