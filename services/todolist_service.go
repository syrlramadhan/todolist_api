package services

import "github.com/syrlramadhan/todolist_api/repositories"

type TodoListService interface {
}

type todoListServiceImpl struct {
	repo repositories.TodoListRespository
}

func NewTodoListService(repo repositories.TodoListRespository) TodoListService {
	return &todoListServiceImpl{
		repo: repo,
	}
}