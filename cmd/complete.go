package cmd

import (
	"fmt"
	"log"
	"strconv"

	"todo/internal/util"

	"github.com/spf13/cobra"
)

var completeCmd = &cobra.Command{
	Use:   "complete",
	Short: "Complete a task",
	Run:   complete,
	Args:  cobra.ExactArgs(1),
}

func init() {
	rootCmd.AddCommand(completeCmd)
}

func complete(cmd *cobra.Command, args []string) {
	taskStr := args[0]
	taskID, err := strconv.Atoi(taskStr)
	if err != nil {
		log.Fatalf("Usage: complete <int>")
	}

	found := false
	for _, task := range todoList.Tasks {
		if task.ID == taskID {
			task.Completed = true
			found = true

			fmt.Printf("Completed task: %s!\n", task.Title)
		}
	}

	if !found {
		log.Fatalf("%d is not a valid task ID", taskID)
	}

	util.WriteTodoList(todoList)
}
