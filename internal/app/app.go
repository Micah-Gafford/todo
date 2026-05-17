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
	ListPath string
}

func NewApp() *App {
	return &App{
		todo.NewTodoList(),
		termenv.NewOutput(os.Stdout),
		util.HomeDirPath(),
	}
}

func (app *App) LoadTasks() {
	app.TodoList = todo.NewTodoList()
	data, err := os.ReadFile(util.HomeDirPath())
	if err != nil {
		log.Fatalf("error opening todo list json file at: %s. please ensure file exists. error: %v", util.HomeDirPath(), err)
	}

	err = json.Unmarshal(data, &app.TodoList)
	if err != nil {
		log.Fatalf("error decoding todo list json file: %v", err)
	}
}
