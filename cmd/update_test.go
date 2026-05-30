package cmd

import (
	"testing"

	"todo/internal/todo"
)

func TestUpdateTask(t *testing.T) {
	tt := []struct {
		name     string
		newTitle string
		expected string
		task     *todo.Task
	}{
		{
			name:     "Update task",
			newTitle: "New Title",
			expected: "New Title",
			task: &todo.Task{
				ID:    0,
				Title: "Old Title",
			},
		},
		{
			name:     "Updated with empty string",
			newTitle: "",
			expected: "Old Title",
			task: &todo.Task{
				ID:    0,
				Title: "Old Title",
			},
		},
	}

	for _, tc := range tt {
		updateTask(tc.newTitle, tc.task)
		if tc.expected != tc.task.Title {
			t.Errorf("Test Name: %s, expected: %s, but got %s", tc.name, tc.expected, tc.task.Title)
		}
	}
}
