package cmd

import (
	"fmt"

	"todo/internal/app"

	"github.com/spf13/cobra"
)

func NewListCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List remaining tasks",
		Run: func(cmd *cobra.Command, args []string) {
			list(app)
		},
	}

	return cmd
}

func list(app *app.App) {
	fmt.Printf("%-4s %-50s\n", "ID", "Title")
	fmt.Println("------------------------------------------------------------------------------------------")

	for _, task := range app.TodoList.Tasks {
		title := app.Output.String(task.Title)
		if task.Completed {
			title = title.CrossOut()
		}
		fmt.Printf("%-4d %-50s\n", task.ID, title)
	}
}
