// Package cmd provides cli commands
package cmd

import (
	"fmt"
	"os"

	"todo/internal/app"

	"github.com/spf13/cobra"
)

var rootCmd *cobra.Command

func init() {
	app := app.NewApp()
	app.LoadTasks()
	rootCmd = &cobra.Command{
		Use:   "todo",
		Short: "Todo is a CLI based TODO app",
		Long: `Todo provides a way to for CLI first developers to track
					there tasks without having to switch context.`,
		Run: NewListCmd(app).Run,
	}

	rootCmd.AddCommand(NewAddCommand(app))
	rootCmd.AddCommand(NewCompleteCmd(app))
	rootCmd.AddCommand(NewListCmd(app))
	rootCmd.AddCommand(NewClearCmd(app))
	rootCmd.AddCommand(NewUpdateCmd(app))
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
