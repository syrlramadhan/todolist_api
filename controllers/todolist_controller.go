package controllers

import "github.com/syrlramadhan/todolist_api/services"

type TodoListController interface {
}

type todoListControllerImpl struct {
	service services.TodoListService
}

func NewTodoListController(service services.TodoListService) TodoListController {
	return &todoListControllerImpl{
		service: service,
	}
}
