// Package cmd provides cli commands
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"todo/internal/todo"
	"todo/internal/util"

	"github.com/spf13/cobra"
)

var todoList *todo.TodoList

var rootCmd = &cobra.Command{
	Use:   "todo",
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

func LoadTasks(cmd *cobra.Command, args []string) {
	//	home, err := os.UserHomeDir()
	//	if err != nil {
	//		log.Fatalf("error finding users home directory. ensure home directory exists on the Path. error: %v", err)
	//	}
	//
	//	filePath := fmt.Sprintf("%s/todo.json", home)

	todoList = todo.NewTodoList()
	data, err := os.ReadFile(util.FilePath)
	if err != nil {
		log.Fatalf("error opening todo list json file at: %s. please ensure file exists. error: %v", util.FilePath, err)
	}

	err = json.Unmarshal(data, &todoList)
	if err != nil {
		log.Fatalf("error decoding todo list json file: %v", err)
	}
}
