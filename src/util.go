package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func checkx(err error, msg string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s. %s\n", msg, err)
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

func isOutputTerminal() bool {
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fileInfo.Mode()&os.ModeCharDevice != 0
}

func getStdin() (arr []string, piped bool, err error) {
	piped, err = isInputFromPipe()
	if err != nil || !piped {
		return nil, false, err
	}
	arr, err = readLines(os.Stdin)
	if err != nil {
		return nil, true, err
	}
	return arr, true, nil
}

func readLines(r io.Reader) ([]string, error) {
	reader := bufio.NewReader(r)
	var arr []string
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			arr = append(arr, line)
		}
		if err == io.EOF {
			return arr, nil
		}
		if err != nil {
			return nil, err
		}
	}
}
