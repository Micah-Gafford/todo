package cmd

import (
	"log"
	"strconv"

	"todo/internal/app"
	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

func NewCompleteCmd(app *app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "complete",
		Short: "Complete a task",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			found := completeTask(args, app.TodoList)

			for id, ok := range found {
				if !ok {
					log.Fatalf("%d is not a valid task ID", id)
				}
			}

			util.WriteTodoList(app.TodoList, app.ListPath)
		},
		PostRun: NewListCmd(app).Run,
	}

	return cmd
}

func completeTask(taskIDs []string, todoList *todo.TodoList) map[int]bool {
	found := make(map[int]bool, len(taskIDs))
	for _, id := range taskIDs {
		taskID, err := strconv.Atoi(id)
		if err != nil {
			log.Fatalf("Usage: complete [INT]...")
		}

		tasks := todoList.Tasks
		for _, task := range tasks {
			if task.ID == taskID {
				found[taskID] = true
				task.Completed = true
			}
		}

		if _, ok := found[taskID]; !ok {
			found[taskID] = false
		}
	}

	return found
}
