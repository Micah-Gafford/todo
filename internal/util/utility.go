package util

import (
	"encoding/json"
	"log"
	"os"

	"todo/internal/todo"
)

const FilePath = "./data/todo.json"

func WriteTodoList(todoList *todo.TodoList) {
	file, err := os.Create(FilePath)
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
