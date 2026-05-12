package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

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
	newTask := Task{
		ID:        len(todoList.Tasks) + 1,
		Title:     args[0],
		Priority:  severity,
		Completed: false,
		CreatedOn: time.Now(),
	}

	todoList.Tasks = append(todoList.Tasks, newTask)

	file, err := os.Create(filePath)
	if err != nil {
		log.Fatalf("error opening task to file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(&todoList)
	if err != nil {
		log.Fatalf("error writing new task to file: %v", err)
	}

	fmt.Printf("Added new task -- #%d: %s\n", newTask.ID, newTask.Title)
}
