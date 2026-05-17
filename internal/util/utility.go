package util

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"todo/internal/todo"
)

func HomeDirPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("error finding users home directory. ensure home directory exists on the Path. error: %v", err)
	}

	return fmt.Sprintf("%s/todo.json", home)
}

func WriteTodoList(todoList *todo.TodoList, writePath string) {
	file, err := os.Create(writePath)
	if err != nil {
		log.Fatalf("error opening task to file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(&todoList)
	if err != nil {
		log.Fatalf("error writing new task to file: %v", err)
	}
}
