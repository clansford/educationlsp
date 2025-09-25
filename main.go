package main

import (
	"bufio"
	"educationlsp/rpc"
	"log"
	"os"
)

func main() {
	logger := getLogger("/Users/czl0522/stuff/practice/golang/educationlsp/log.txt")
	logger.Println("Started")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	for scanner.Scan() {
		msg := scanner.Text()
		handleMessage(logger, msg)
	}
}

func handleMessage(logger *log.Logger, msg any) {
	logger.Println(msg)
}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic("hey, you didn't give me a good file")
	}
	return log.New(logfile, "[educationlsp]", log.Ldate|log.Ltime|log.Lshortfile)
}
