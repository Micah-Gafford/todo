package cmd

import (
	"log"
	"os"
)

func tempTodoFile() *os.File {
	f, err := os.CreateTemp("", "todo")
	if err != nil {
		log.Fatalf("error creating temp file for test: %v", err)
	}

	return f
}
