package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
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

	// If the update is interrupted, you can recover from the old file since
	// it remains intact, this is the reason why we use a temporary file.
	// Concurrent readers won’t get half written data.
	// Readers will find the new file by simply renaming the file
	// to the existing one.

	tmp := fmt.Sprintf("%s.tmp.%d", DEFAULT_DB_PATH, rand.Int())

	fp, err := os.OpenFile(tmp, syscall.O_CREAT|syscall.O_WRONLY|syscall.O_TRUNC, 0664)
	if err != nil {
		panic(fmt.Sprintf("error during file open %s", err))
	}

	// NOTE: official docs of this projects uses defer, maybe take a look
	_, err = fp.Write(data)
	if err != nil {
		panic(fmt.Sprintf("error during file write %s", err))
	}
	log.Printf(`"%s" saved succesfully`, data)

	// Sync is the syscall that requests and confirms that the file data is really written.
	// This is required because there may be many levels of buffering: the OS page cache;
	// the on-device RAM. After a successful fsync, the data is considered permanent on the
	// final medium. The Golang Sync() just calls fsync.
	// A file write doesn’t reach disk synchronously, there are multiple levels of buffering
	// (OS page cache and on-device RAM). fsync flushes pending data and waits until it’s done.
	// This makes writes durable
	err = fp.Sync()
	if err != nil {
		panic(fmt.Sprintf("error during file sync %s", err))
	}
	// Renaming a file to an existing one replaces it atomically; deleting the
	// old file is not needed (and not correct).
	// Rename is NOT atomic with respect to power loss; it’s not even durable. You
	// need an extra fsync on the parent directory,
	// NOTE: If fsync fails, the DB update fails, but what if you read the file afterwards?
	// You may get the new data even if fsync failed (because of the OS page cache)!
	// This behavior is filesystem dependent.
	return os.Rename(tmp, DEFAULT_DB_PATH)
	//TODO: handle concurrent write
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
