package cmd

import (
	"reflect"
	"testing"

	"todo/internal/todo"
)

func TestCompleteTaskInt(t *testing.T) {
	tt := []struct {
		name          string
		input         []string
		initTasks     []*todo.Task
		expectedTasks []*todo.Task
		expectedFound map[int]bool
	}{
		{
			name:  "complete single task",
			input: []string{"0"},
			initTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: false,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
			},
			expectedTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: true,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
			},
			expectedFound: map[int]bool{
				0: true,
			},
		},
		{
			name:  "complete multiple tasks",
			input: []string{"0", "2"},
			initTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: false,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
				{
					ID:        2,
					Title:     "Task 3",
					Completed: false,
				},
			},
			expectedTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: true,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
				{
					ID:        2,
					Title:     "Task 3",
					Completed: true,
				},
			},
			expectedFound: map[int]bool{
				0: true,
				2: true,
			},
		},
		{
			name:  "provided task IDs not found",
			input: []string{"3", "4"},
			initTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: false,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
			},
			expectedTasks: []*todo.Task{
				{
					ID:        0,
					Title:     "Task 1",
					Completed: false,
				},
				{
					ID:        1,
					Title:     "Task 2",
					Completed: false,
				},
			},
			expectedFound: map[int]bool{
				3: false,
				4: false,
			},
		},
	}
	for _, tc := range tt {
		todoList := todo.NewTodoList()
		todoList.Tasks = tc.initTasks

		found := completeTask(tc.input, todoList)

		if !reflect.DeepEqual(todoList.Tasks, tc.expectedTasks) {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.expectedTasks, todoList.Tasks)
		}

		if !reflect.DeepEqual(found, tc.expectedFound) {
			t.Errorf("expected %v for found map, got %v", tc.expectedFound, found)
		}
	}
}
