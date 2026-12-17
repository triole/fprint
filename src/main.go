package main

import (
	"fmt"
	"os"
	"strings"

	figure "fprint/src/figure"
)

func main() {
	parseArgs()

	if CLI.ListFonts == true {
		checkx(figure.PrintFontList(), "Unable to list fonts")
		os.Exit(0)
	}

	var stdin []string
	var piped bool
	if len(CLI.Message) == 0 {
		var err error
		stdin, piped, err = getStdin()
		checkx(err, "Unable to read standard input")
	}
	msgArr := resolveMessage(CLI.Message, stdin, piped)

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

func resolveMessage(cliArgs, stdin []string, stdinPiped bool) []string {
	if len(cliArgs) > 0 {
		return []string{strings.Join(cliArgs, " ")}
	}
	if stdinPiped && len(stdin) > 0 {
		return stdin
	}
	return nil
}
