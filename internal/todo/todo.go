// Package todo holds todo json schema
package todo

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoList struct {
	Tasks []*Task `json:"tasks"`
}

func NewTodoList() *TodoList {
	return &TodoList{
		Tasks: []*Task{},
	}
}
