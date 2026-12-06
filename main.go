package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
)

const (
	InsertCommand = "INSERT"
)

const DEFAULT_DB_PATH = "./sql.db"

// SaveData is the function that opens (and create if that's the case) a file in [DEFAULT_DB_PATH],
// inserts data and syncs.
//
// The [syscall.O_CREAT] flag creates the file if it doesn’t exist,
// and the [syscall.O_TRUNC] flag discards the previous data if the file exists.
func SaveData(data []byte) error {
	fp, err := os.OpenFile(DEFAULT_DB_PATH, syscall.O_CREAT|syscall.O_WRONLY|syscall.O_TRUNC, 0664)
	if err != nil {
		panic(fmt.Sprintf("error during file write %s", err))
	}

	// NOTE: official docs of this projects uses defer, maybe take a look
	_, err = fp.Write(data)
	if err != nil {
		panic(fmt.Sprintf("error during file sync %s", err))
	}
	log.Printf(`"%s" saved succesfully`, data)

	// Sync is the syscall that requests and confirms that the file data is really written.
	// This is required because there may be many levels of buffering: the OS page cache;
	// the on-device RAM. After a successful fsync, the data is considered permanent on the
	// final medium. The Golang Sync() just calls fsync.
	return fp.Sync()
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		userInput := strings.Fields(input.Text())
		command := userInput[0]
		data := userInput[1]
		switch command {
		case InsertCommand:
			textToByte := []byte(data)
			err := SaveData(textToByte)
			if err != nil {
				panic(err)
			}
		default:
			panic("command not found")
		}

		err := input.Err()
		if err != nil {
			panic(err)
		}

	}
}
