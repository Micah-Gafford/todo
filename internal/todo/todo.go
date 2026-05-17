// Package todo holds todo json schema
package todo

import "fmt"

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

func (t *Task) String() string {
	return fmt.Sprintf("Task{ID: %d, Title: %s, Completed: %v}", t.ID, t.Title, t.Completed)
}
