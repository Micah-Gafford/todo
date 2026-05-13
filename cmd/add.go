package cmd

import (
	"fmt"
	"time"

	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

var severity string

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "add a new task to the todo list",
	Run:   addTask,
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&severity,
		"severity",
		"s",
		"medium",
		"Set the severity level for the added task",
	)
}

func addTask(cmd *cobra.Command, args []string) {
	newTask := &todo.Task{
		ID:        len(todoList.Tasks) + 1,
		Title:     args[0],
		Priority:  severity,
		Completed: false,
		CreatedOn: time.Now(),
	}

	todoList.Tasks = append(todoList.Tasks, newTask)

	util.WriteTodoList(todoList)

	fmt.Printf("Added new task -- #%d: %s\n", newTask.ID, newTask.Title)
}
