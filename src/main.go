package main

import (
	"fmt"
	"os"

	figure "fprint/src/figure"
)

func main() {
	parseArgs()

	if CLI.ListFonts == true {
		figure.PrintFontList()
		os.Exit(0)
	}

	var msgArr []string
	if CLI.Message == "" {
		stdin, piped, err := getStdin()
		checkx(err, "Unable to read standard input")
		if piped && len(stdin) == 0 && CLI.Config == "" {
			return
		}
		msgArr = stdin
	} else {
		msgArr = []string{CLI.Message}
	}

	msg := initConfig(CLI.Config, msgArr)

	if CLI.PrintExamples == true {
		fontList := figure.GetFontList()
		for _, font := range fontList {
			fmt.Printf("\n\nFont %q\n", font)
			for i := range msg.Txt {
				msg.Txt[i].Fnt = font
			}
			printMessage(msg)
		}
	} else {
		printMessage(msg)
	}
}
