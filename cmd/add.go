package cmd

import (
	"fmt"

	"todo/internal/app"
	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

func NewAddCommand(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "add a new task to the todo list",
		Args:    cobra.ExactArgs(1),
		PostRun: NewListCmd(app).Run,
		RunE: func(cmd *cobra.Command, args []string) error {
			newTask := &todo.Task{
				ID:        len(app.TodoList.Tasks),
				Title:     args[0],
				Completed: false,
			}

			app.TodoList.Tasks = append(app.TodoList.Tasks, newTask)

			util.WriteTodoList(app.TodoList, app.ListPath)

			fmt.Printf("Added new task: %s\n", newTask.Title)
			return nil
		},
	}

	return cmd
}
