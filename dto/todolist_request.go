package dto

type TodoListRequest struct {
	Title       int    `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}
