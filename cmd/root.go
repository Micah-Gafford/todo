// Package cmd provides cli commands
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
)

const filePath = "./data/todo.json"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Priority  string    `json:"priority"`
	Completed bool      `json:"completed"`
	CreatedOn time.Time `json:"created_on"`
}

type TodoList struct {
	Tasks []Task `json:"tasks"`
}

var todoList TodoList

var rootCmd = &cobra.Command{
	Use:   "Todo",
	Short: "Todo is a CLI based TODO app",
	Long: `Todo provides a way to for CLI first developers to track
					there tasks without having to switch context.`,
	Run:              List,
	PersistentPreRun: LoadTasks,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func List(cmd *cobra.Command, args []string) {
	fmt.Printf("%-4s %-60s %-10s %-10s\n", "ID", "Title", "Priority", "Created On")
	fmt.Println("------------------------------------------------------------------------------------------")

	for _, task := range todoList.Tasks {
		if !task.Completed {
			fmt.Printf("%-4d %-60s %-10s %-10s\n", task.ID, task.Title, task.Priority, task.CreatedOn.Format("2006-01-02"))
		}
	}
}

func LoadTasks(cmd *cobra.Command, args []string) {
	//	home, err := os.UserHomeDir()
	//	if err != nil {
	//		log.Fatalf("error finding users home directory. ensure home directory exists on the Path. error: %v", err)
	//	}
	//
	//	filePath := fmt.Sprintf("%s/todo.json", home)
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("error opening todo list json file at: %s. please ensure file exists. error: %v", filePath, err)
	}

	err = json.Unmarshal(data, &todoList)
	if err != nil {
		log.Fatalf("error decoding todo list json file: %v", err)
	}
}
