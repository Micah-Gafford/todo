package cmd

import (
	"reflect"
	"testing"

	"todo/internal/app"
	"todo/internal/todo"
)

func TestAddTask(t *testing.T) {
	tt := []struct {
		name     string
		args     []string
		expected *todo.TodoList
	}{
		{
			name: "add one task",
			args: []string{"task1"},
			expected: &todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "task1",
						Completed: false,
					},
				},
			},
		},
		{
			name: "add multiple tasks",
			args: []string{"task1", "task2"},
			expected: &todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "task1",
						Completed: false,
					},
					{
						ID:        1,
						Title:     "task2",
						Completed: false,
					},
				},
			},
		},
	}

	for _, tc := range tt {
		f := tempTodoFile()
		defer f.Close()

		app := app.NewApp()
		app.ListPath = f.Name()

		for _, task := range tc.args {
			addTask(app, task)
		}

		if !reflect.DeepEqual(tc.expected, app.TodoList) {
			t.Errorf("%s: expected: %v, got: %v", tc.name, tc.expected, app.TodoList)
		}
	}
}
