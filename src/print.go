package main

import (
	"fmt"

	figure "fprint/src/figure"
)

func printMessage(msg tConf) {
	isTerminal := isOutputTerminal()
	for _, el := range msg.Txt {
		color := ""
		if el.ColExplicit || isTerminal {
			color = el.Col
		}
		if el.Fnt == "" {
			if color == "" {
				fmt.Printf("\n%s\n", el.Txt)
				continue
			}
			txt, err := figure.Colorize(el.Txt, color)
			checkx(err, "Unable to colorize text")
			fmt.Printf("\n%s\n", txt)
			continue
		}
		fig, err := figure.NewColorFigure(el.Txt, el.Fnt, color, true)
		checkx(err, "Unable to print message")
		fmt.Printf("\n")
		checkx(fig.Print(), "Unable to print message")
	}
	fmt.Printf("\n\n")
}
