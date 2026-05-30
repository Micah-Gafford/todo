package cmd

import (
	"fmt"

	"todo/internal/app"
	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

func NewUpdateCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "update the title of an existing task",
		RunE: func(cmd *cobra.Command, args []string) error {
			taskID, err := cmd.Flags().GetInt("task")
			if err != nil {
				return err
			}
			if taskID == -1 {
				return fmt.Errorf("invalid task ID: %d", taskID)
			}

			newTitle, err := cmd.Flags().GetString("title")
			if err != nil {
				return err
			}

			if newTitle == "" {
				return fmt.Errorf("invalid new title: %s", newTitle)
			}

			task := getTask(taskID, app.TodoList.Tasks)
			if task == nil {
				return fmt.Errorf("invalid task ID: %d", taskID)
			}

			updateTask(newTitle, task)
			util.WriteTodoList(app.TodoList, app.ListPath)
			list(app)

			return nil
		},
	}

	cmd.Flags().Int("task", -1, "task ID to update")
	cmd.Flags().String("title", "", "new title to assign to task")
	if err := cmd.MarkFlagRequired("task"); err != nil {
		panic(err)
	}
	if err := cmd.MarkFlagRequired("title"); err != nil {
		panic(err)
	}

	return cmd
}

func updateTask(newTitle string, task *todo.Task) {
	if newTitle == "" {
		fmt.Println("Cannot update a task title with an empty string. Keeping existing task title.")
		return
	}

	task.Title = newTitle
}

func getTask(id int, todoList []*todo.Task) *todo.Task {
	for _, task := range todoList {
		if task.ID == id {
			return task
		}
	}

	return nil
}
