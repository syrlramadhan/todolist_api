package services

import (
	"context"
	"database/sql"

	"github.com/syrlramadhan/todolist_api/dto"
	"github.com/syrlramadhan/todolist_api/models"
	"github.com/syrlramadhan/todolist_api/repositories"
)

type TodoListService interface {
	Create(ctx context.Context, todoReq dto.TodoListRequest) (dto.TodoListResponse, error)
	GetAll(ctx context.Context) ([]dto.TodoListResponse, error)
	GetById(ctx context.Context, id int) (dto.TodoListResponse, error)
	Update(ctx context.Context, id int, todoReq dto.TodoListRequest) (dto.TodoListResponse, error)
	Delete(ctx context.Context, id int) error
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

// Create implements TodoListService.
func (t *todoListServiceImpl) Create(ctx context.Context, todoReq dto.TodoListRequest) (dto.TodoListResponse, error) {
	tx, err := t.DB.Begin()
	if err != nil {
		return dto.TodoListResponse{}, err
	}
	defer tx.Commit()

	todolistModel := models.TodoList{
		Title:       todoReq.Title,
		Description: todoReq.Description,
		Completed:   todoReq.Completed,
	}

	todolist, err := t.repo.Create(ctx, tx, todolistModel)
	if err != nil {
		return dto.TodoListResponse{}, err
	}

	return dto.TodoListResponse{
		ID:          todolist.ID,
		Title:       todolist.Title,
		Description: todolist.Description,
		Completed:   todolist.Completed,
	}, nil
}

// GetAll implements TodoListService.
func (t *todoListServiceImpl) GetAll(ctx context.Context) ([]dto.TodoListResponse, error) {
	tx, err := t.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Commit()

	todolists, err := t.repo.Get(ctx, tx)
	if err != nil {
		return nil, err
	}

	var responses []dto.TodoListResponse
	for _, todolist := range todolists {
		response := dto.TodoListResponse{
			ID:          todolist.ID,
			Title:       todolist.Title,
			Description: todolist.Description,
			Completed:   todolist.Completed,
		}
		responses = append(responses, response)
	}

	return responses, nil
}

// GetById implements TodoListService.
func (t *todoListServiceImpl) GetById(ctx context.Context, id int) (dto.TodoListResponse, error) {
	tx, err := t.DB.Begin()
	if err != nil {
		return dto.TodoListResponse{}, err
	}
	defer tx.Commit()

	todolist, err := t.repo.GetById(ctx, tx, id)
	if err != nil {
		return dto.TodoListResponse{}, err
	}

	return dto.TodoListResponse{
		ID:          todolist.ID,
		Title:       todolist.Title,
		Description: todolist.Description,
		Completed:   todolist.Completed,
	}, nil
}

// Update implements TodoListService.
func (t *todoListServiceImpl) Update(ctx context.Context, id int, todoReq dto.TodoListRequest) (dto.TodoListResponse, error) {
	tx, err := t.DB.Begin()
	if err != nil {
		return dto.TodoListResponse{}, err
	}
	defer tx.Commit()

	todolistModel := models.TodoList{
		ID:          id,
		Title:       todoReq.Title,
		Description: todoReq.Description,
		Completed:   todoReq.Completed,
	}

	todolist, err := t.repo.Update(ctx, tx, todolistModel)
	if err != nil {
		return dto.TodoListResponse{}, err
	}

	return dto.TodoListResponse{
		ID:          todolist.ID,
		Title:       todolist.Title,
		Description: todolist.Description,
		Completed:   todolist.Completed,
	}, nil
}

// Delete implements TodoListService.
func (t *todoListServiceImpl) Delete(ctx context.Context, id int) error {
	tx, err := t.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Commit()

	err = t.repo.Delete(ctx, tx, id)
	if err != nil {
		return err
	}

	return nil
}
