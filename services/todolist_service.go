package services

import (
	"database/sql"

	"github.com/syrlramadhan/todolist_api/repositories"
)

type TodoListService interface {
}

type todoListServiceImpl struct {
	repo repositories.TodoListRespository
	DB   *sql.DB
}

func NewTodoListService(repo repositories.TodoListRespository, db *sql.DB) TodoListService {
	return &todoListServiceImpl{
		repo: repo,
		DB:   db,
	}
}
