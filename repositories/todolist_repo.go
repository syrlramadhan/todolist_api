package repositories

type TodoListRespository interface {

}

type todoListRespositoryImpl struct {
	
}

func NewTodoListRepository() TodoListRespository {
	return &todoListRespositoryImpl{}
}