package httpErrors

import (
	"errors"
)

const (
	ErrBadRequest     = "Bad request"
	ErrNotFound       = "Not Found"
	ErrBadQueryParams = "Invalid query params"
)

var (
	BadRequest          = errors.New("Bad request")
	NotFound            = errors.New("Not Found")
	NotRequiredFields   = errors.New("No such required fields")
	BadQueryParams      = errors.New("Invalid query params")
	InternalServerError = errors.New("Internal Server Error")
	RequestTimeoutError = errors.New("Request Timeout")

	//Custom
	ErrParentDepartmentNotFound = errors.New("Parent department not found")
	ErrDepartmentNameConflict   = errors.New("Department with this name already exists in this parent")
	ErrDepartmentCycleConflict  = errors.New("Department cannot create cyclic hierarchy")
)

// Далее можно сделать унифицированный вид и обработку JSON объектов и ошибок, включая чтение Request
