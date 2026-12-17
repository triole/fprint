package main

import (
	"fmt"
	"os"

	figure "fprint/src/figure"
)

func main() {
	parseArgs()

	if CLI.ListFonts == true {
		checkx(figure.PrintFontList(), "Unable to list fonts")
		os.Exit(0)
	}

	var msgArr []string
	if CLI.Message == nil {
		stdin, piped, err := getStdin()
		checkx(err, "Unable to read standard input")
		if piped && len(stdin) == 0 && CLI.Config == "" {
			return
		}
		msgArr = stdin
	} else {
		msgArr = []string{*CLI.Message}
	}

	msg := initConfig(CLI.Config, msgArr)

	if CLI.PrintExamples == true {
		fontList, err := figure.GetFontList()
		checkx(err, "Unable to list fonts")
		for _, font := range fontList {
			fmt.Printf("\n\nFont %q\n", font)
			fontMsg := tConf{Txt: make([]tLine, len(msg.Txt))}
			for i, el := range msg.Txt {
				el.Fnt = font
				fontMsg.Txt[i] = el
			}
			printMessage(fontMsg)
		}
	} else {
		printMessage(msg)
	}
}
