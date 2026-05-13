package todo

import "time"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Priority  string    `json:"priority"`
	Completed bool      `json:"completed"`
	CreatedOn time.Time `json:"created_on"`
}

type TodoList struct {
	Tasks []*Task `json:"tasks"`
}

func NewTodoList() *TodoList {
	return &TodoList{
		Tasks: []*Task{},
	}
}
