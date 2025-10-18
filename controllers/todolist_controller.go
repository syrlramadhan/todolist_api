package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/syrlramadhan/todolist_api/dto"
	"github.com/syrlramadhan/todolist_api/services"
)

type TodoListController interface {
	Create(write http.ResponseWriter, req *http.Request, params httprouter.Params)
	GetAll(write http.ResponseWriter, req *http.Request, params httprouter.Params)
	GetById(write http.ResponseWriter, req *http.Request, params httprouter.Params)
	Update(write http.ResponseWriter, req *http.Request, params httprouter.Params)
	Delete(write http.ResponseWriter, req *http.Request, params httprouter.Params)
}

type todoListControllerImpl struct {
	service services.TodoListService
}

func NewTodoListController(service services.TodoListService) TodoListController {
	return &todoListControllerImpl{
		service: service,
	}
}

// Create implements TodoListController.
func (t *todoListControllerImpl) Create(write http.ResponseWriter, req *http.Request, params httprouter.Params) {
	todolist := dto.TodoListRequest{}
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&todolist)
	if err != nil {
		http.Error(write, "invalid request body", http.StatusBadRequest)
		return
	}

	responseDTO, err := t.service.Create(req.Context(), todolist)
	if err != nil {
		http.Error(write, "failed to create todo list", http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(write)
	err = encoder.Encode(responseDTO)
	if err != nil {
		http.Error(write, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetAll implements TodoListController.
func (t *todoListControllerImpl) GetAll(write http.ResponseWriter, req *http.Request, params httprouter.Params) {
	responseDTOs, err := t.service.GetAll(req.Context())
	if err != nil {
		http.Error(write, "failed to get todo lists", http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(write)
	err = encoder.Encode(responseDTOs)
	if err != nil {
		http.Error(write, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetById implements TodoListController.
func (t *todoListControllerImpl) GetById(write http.ResponseWriter, req *http.Request, params httprouter.Params) {
	idParam := params.ByName("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(write, "invalid id parameter", http.StatusBadRequest)
		return
	}

	responseDTO, err := t.service.GetById(req.Context(), id)
	if err != nil {
		http.Error(write, "failed to get todo list", http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(write)
	err = encoder.Encode(responseDTO)
	if err != nil {
		http.Error(write, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Update implements TodoListController.
func (t *todoListControllerImpl) Update(write http.ResponseWriter, req *http.Request, params httprouter.Params) {
	idParam := params.ByName("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(write, "invalid id parameter", http.StatusBadRequest)
		return
	}

	todolist := dto.TodoListRequest{}
	decoder := json.NewDecoder(req.Body)
	err = decoder.Decode(&todolist)
	if err != nil {
		http.Error(write, "invalid request body", http.StatusBadRequest)
		return
	}

	responseDTO, err := t.service.Update(req.Context(), id, todolist)
	if err != nil {
		http.Error(write, "failed to update todo list", http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(write)
	err = encoder.Encode(responseDTO)
	if err != nil {
		http.Error(write, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

// Delete implements TodoListController.
func (t *todoListControllerImpl) Delete(write http.ResponseWriter, req *http.Request, params httprouter.Params) {
	idParam := params.ByName("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(write, "invalid id parameter", http.StatusBadRequest)
		return
	}

	err = t.service.Delete(req.Context(), id)
	if err != nil {
		http.Error(write, "failed to delete todo list", http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)
	response := map[string]string{"message": "todo list deleted successfully"}
	encoder := json.NewEncoder(write)
	err = encoder.Encode(response)
	if err != nil {
		http.Error(write, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
