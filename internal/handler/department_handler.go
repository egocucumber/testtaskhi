package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/testhit/app/internal/domain"
	"github.com/testhit/app/internal/service"
)

type DepartmentHandler struct {
	svc service.DepartmentService
}

func NewDepartmentHandler(svc service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	dept, err := h.svc.Create(req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, dept)
}

func (h *DepartmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	depth := 1
	if d := r.URL.Query().Get("depth"); d != "" {
		depth, err = strconv.Atoi(d)
		if err != nil || depth < 1 {
			writeError(w, http.StatusBadRequest, "depth must be a positive integer")
			return
		}
		if depth > 5 {
			depth = 5
		}
	}

	includeEmployees := true
	if ie := r.URL.Query().Get("include_employees"); ie != "" {
		includeEmployees, err = strconv.ParseBool(ie)
		if err != nil {
			writeError(w, http.StatusBadRequest, "include_employees must be true or false")
			return
		}
	}

	node, err := h.svc.GetTree(id, depth, includeEmployees)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, node)
}

func (h *DepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req := domain.UpdateDepartmentRequest{}

	if nameRaw, ok := raw["name"]; ok {
		var name string
		if err := json.Unmarshal(nameRaw, &name); err != nil {
			writeError(w, http.StatusBadRequest, "invalid name value")
			return
		}
		req.Name = &name
	}

	if parentRaw, ok := raw["parent_id"]; ok {
		if string(parentRaw) == "null" {
			req.ClearParent = true
		} else {
			var parentID int
			if err := json.Unmarshal(parentRaw, &parentID); err != nil {
				writeError(w, http.StatusBadRequest, "invalid parent_id value")
				return
			}
			req.ParentID = &parentID
		}
	}

	dept, err := h.svc.Update(id, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dept)
}

func (h *DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		writeError(w, http.StatusBadRequest, "mode query parameter is required")
		return
	}

	req := domain.DeleteDepartmentRequest{Mode: mode}

	if rID := r.URL.Query().Get("reassign_to_department_id"); rID != "" {
		rid, err := strconv.Atoi(rID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid reassign_to_department_id")
			return
		}
		req.ReassignToDepartmentID = &rid
	}

	if err := h.svc.Delete(id, req); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
