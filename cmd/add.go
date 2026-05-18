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
		Args:    cobra.MinimumNArgs(1),
		PostRun: NewListCmd(app).Run,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, task := range args {
				addTask(app, task)
			}

			util.WriteTodoList(app.TodoList, app.ListPath)

			return nil
		},
	}

	return cmd
}

func addTask(app *app.App, task string) {
	newTask := &todo.Task{
		ID:        len(app.TodoList.Tasks),
		Title:     task,
		Completed: false,
	}

	app.TodoList.Tasks = append(app.TodoList.Tasks, newTask)
	fmt.Printf("Added new task: %s\n", newTask.Title)
}
