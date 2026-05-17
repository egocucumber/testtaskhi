package handler

import (
	"net/http"

	"github.com/testhit/app/internal/middleware"
	"github.com/testhit/app/internal/service"
)

func NewRouter(deptSvc service.DepartmentService, empSvc service.EmployeeService) http.Handler {
	mux := http.NewServeMux()

	deptHandler := NewDepartmentHandler(deptSvc)
	empHandler := NewEmployeeHandler(empSvc)

	mux.HandleFunc("POST /departments/", deptHandler.Create)
	mux.HandleFunc("GET /departments/{id}", deptHandler.Get)
	mux.HandleFunc("PATCH /departments/{id}", deptHandler.Update)
	mux.HandleFunc("DELETE /departments/{id}", deptHandler.Delete)
	mux.HandleFunc("POST /departments/{id}/employees/", empHandler.Create)

	return middleware.Logger(mux)
}
