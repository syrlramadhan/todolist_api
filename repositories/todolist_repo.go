package repositories

import (
	"context"
	"database/sql"

	"github.com/syrlramadhan/todolist_api/models"
)

type TodoListRespository interface {
	Create(ctx context.Context, tx *sql.Tx, todolist models.TodoList) (models.TodoList, error)
	Get(ctx context.Context, tx *sql.Tx) ([]models.TodoList, error)
	GetById(ctx context.Context, tx *sql.Tx, id int) (models.TodoList, error)
	Update(ctx context.Context, tx *sql.Tx, todolist models.TodoList) (models.TodoList, error)
	Delete(ctx context.Context, tx *sql.Tx, id int) error
}

type todoListRespositoryImpl struct {
}

func NewTodoListRepository() TodoListRespository {
	return &todoListRespositoryImpl{}
}

// Create implements TodoListRespository.
func (t *todoListRespositoryImpl) Create(ctx context.Context, tx *sql.Tx, todolist models.TodoList) (models.TodoList, error) {
	query := "INSERT INTO todolist (id, title, description, complete) VALUES (?, ?, ?, ?)"
	_, err := tx.ExecContext(ctx, query, todolist.ID, todolist.Title, todolist.Description, todolist.Completed)
	if err != nil {
		return models.TodoList{}, err
	}

	return todolist, nil
}

// Get implements TodoListRespository.
func (t *todoListRespositoryImpl) Get(ctx context.Context, tx *sql.Tx) ([]models.TodoList, error) {
	query := "SELECT id, title, description, complete FROM todolist"
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todolists []models.TodoList
	for rows.Next() {
		var todolist models.TodoList
		err := rows.Scan(&todolist.ID, &todolist.Title, &todolist.Description, &todolist.Completed)
		if err != nil {
			return nil, err
		}
		todolists = append(todolists, todolist)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return todolists, nil
}

// GetById implements TodoListRespository.
func (t *todoListRespositoryImpl) GetById(ctx context.Context, tx *sql.Tx, id int) (models.TodoList, error) {
	query := "SELECT id, title, description, complete FROM todolist WHERE id = ?"
	row := tx.QueryRowContext(ctx, query, id)

	var todolist models.TodoList
	err := row.Scan(&todolist.ID, &todolist.Title, &todolist.Description, &todolist.Completed)
	if err != nil {
		return models.TodoList{}, err
	}

	return todolist, nil
}

// Update implements TodoListRespository.
func (t *todoListRespositoryImpl) Update(ctx context.Context, tx *sql.Tx, todolist models.TodoList) (models.TodoList, error) {
	query := "UPDATE todolist SET title = ?, description = ?, complete = ? WHERE id = ?"
	_, err := tx.ExecContext(ctx, query, todolist.Title, todolist.Description, todolist.Completed, todolist.ID)
	if err != nil {
		return models.TodoList{}, err
	}

	return todolist, nil
}

// Delete implements TodoListRespository.
func (t *todoListRespositoryImpl) Delete(ctx context.Context, tx *sql.Tx, id int) error {
	query := "DELETE FROM todolist WHERE id = ?"
	_, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	return nil
}
