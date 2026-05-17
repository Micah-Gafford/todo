package cmd

import (
	"fmt"
	"log"
	"strconv"

	"todo/internal/app"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

func NewCompleteCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Complete a task",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			taskStr := args[0]
			taskID, err := strconv.Atoi(taskStr)
			if err != nil {
				log.Fatalf("Usage: complete <int>")
			}

			found := false

			tasks := app.TodoList.Tasks
			for _, task := range tasks {
				if task.ID == taskID {
					found = true
					task.Completed = true
					fmt.Printf("Completed task: %s!\n", task.Title)
				}
			}

			if !found {
				log.Fatalf("%d is not a valid task ID", taskID)
			}

			util.WriteTodoList(app.TodoList, app.ListPath)
		},
		PostRun: NewListCmd(app).Run,
	}

	return cmd
}
