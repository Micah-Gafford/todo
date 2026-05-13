package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List remaining tasks",
	Run:   List,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func List(cmd *cobra.Command, args []string) {
	fmt.Printf("%-4s %-50s %-10s %-10s %-10s\n", "ID", "Title", "Priority", "Completed", "Created On")
	fmt.Println("------------------------------------------------------------------------------------------")

	for _, task := range todoList.Tasks {
		fmt.Printf("%-4d %-50s %-10s %-10v %-10s\n", task.ID, task.Title, task.Priority, task.Completed, task.CreatedOn.Format("2006-01-02"))
	}
}
