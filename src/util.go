package main

import (
	"bufio"
	"fmt"
	"os"
)

func checkp(err error) {
	if err != nil {
		panic(err)
	}
}

func checkx(err error, msg string) {
	if err != nil {
		fmt.Printf("%s. %s\n", msg, err)
		os.Exit(1)
	}
}

func isInputFromPipe() (bool, error) {
	fileInfo, err := os.Stdin.Stat()
	if err != nil {
		return false, err
	}
	return fileInfo.Mode()&os.ModeCharDevice == 0, nil
}

func getStdin() (arr []string, err error) {
	piped, err := isInputFromPipe()
	if err != nil || !piped {
		return nil, err
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text()
		if text != "" {
			arr = append(arr, text)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return arr, nil
}
