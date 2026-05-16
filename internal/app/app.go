// Package app holds components needed throughout the application
package app

import (
	"encoding/json"
	"log"
	"os"

	"todo/internal/todo"
	"todo/internal/util"

	"github.com/muesli/termenv"
)

type App struct {
	TodoList *todo.TodoList
	Output   *termenv.Output
}

func NewApp() *App {
	return &App{
		todo.NewTodoList(),
		termenv.NewOutput(os.Stdout),
	}
}

func (app *App) LoadTasks() {
	//	home, err := os.UserHomeDir()
	//	if err != nil {
	//		log.Fatalf("error finding users home directory. ensure home directory exists on the Path. error: %v", err)
	//	}
	//
	//	filePath := fmt.Sprintf("%s/todo.json", home)

	app.TodoList = todo.NewTodoList()
	data, err := os.ReadFile(util.FilePath)
	if err != nil {
		log.Fatalf("error opening todo list json file at: %s. please ensure file exists. error: %v", util.FilePath, err)
	}

	err = json.Unmarshal(data, &app.TodoList)
	if err != nil {
		log.Fatalf("error decoding todo list json file: %v", err)
	}
}
