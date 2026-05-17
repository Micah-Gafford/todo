package cmd

import (
	"slices"

	"todo/internal/app"
	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

func NewClearCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear",
		Short: "clear all completed commands from the list",
		Run: func(cmd *cobra.Command, args []string) {
			clear(app)
		},
		PostRun: NewListCmd(app).Run,
	}

	return cmd
}

func clear(app *app.App) {
	tasks := app.TodoList.Tasks

	app.TodoList.Tasks = slices.DeleteFunc(tasks, func(n *todo.Task) bool {
		return n.Completed
	})

	for i, task := range app.TodoList.Tasks {
		task.ID = i
	}

	util.WriteTodoList(app.TodoList, app.ListPath)
}
