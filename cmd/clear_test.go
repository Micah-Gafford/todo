package cmd

import (
	"log"
	"os"
	"reflect"
	"testing"

	"todo/internal/app"
	"todo/internal/todo"
)

func TestClear(t *testing.T) {
	tt := []struct {
		name     string
		input    todo.TodoList
		expected todo.TodoList
	}{
		{
			name: "Clear completed tasks",
			input: todo.TodoList{
				Tasks: []*todo.Task{{
					ID:        0,
					Title:     "completed",
					Completed: true,
				}},
			},
			expected: todo.TodoList{
				Tasks: []*todo.Task{},
			},
		},
		{
			name: "Clear on not completed tasks",
			input: todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "not completed",
						Completed: false,
					},
				},
			},
			expected: todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "not completed",
						Completed: false,
					},
				},
			},
		},
		{
			name: "Clear on mix of tasks",
			input: todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "completed",
						Completed: true,
					},
					{
						ID:        1,
						Title:     "not completed",
						Completed: false,
					},
				},
			},
			expected: todo.TodoList{
				Tasks: []*todo.Task{
					{
						ID:        0,
						Title:     "not completed",
						Completed: false,
					},
				},
			},
		},
	}

	for _, tc := range tt {
		f, err := os.CreateTemp("", "todo")
		if err != nil {
			log.Fatalf("error creating temp file for test: %v", err)
		}

		app := &app.App{TodoList: &tc.input, ListPath: f.Name()}
		clear(app)

		if !reflect.DeepEqual(tc.expected, *app.TodoList) {
			t.Errorf("failed test: %s, got: %+v, expected %+v", tc.name, *app.TodoList, tc.expected)
		}
	}
}
