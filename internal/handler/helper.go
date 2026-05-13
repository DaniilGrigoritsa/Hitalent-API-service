package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func extractDepartmentID(
	r *http.Request,
) (uint, error) {
	path := strings.TrimPrefix(
		r.URL.Path,
		"/departments/",
	)

	parts := strings.Split(path, "/")

	if len(parts) == 0 {
		return 0, errors.New("invalid path")
	}

	id64, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(id64), nil
}
