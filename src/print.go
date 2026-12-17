package main

import (
	"fmt"

	figure "fprint/src/figure"
)

func printMessage(msg tConf) {
	for _, el := range msg.Txt {
		if el.Fnt == "" {
			txt, err := figure.Colorize(el.Txt, el.Col)
			checkx(err, "Unable to colorize text")
			fmt.Printf("\n%s\n", txt)
			continue
		}
		fig, err := figure.NewColorFigure(el.Txt, el.Fnt, el.Col, true)
		checkx(err, "Unable to print message")
		fmt.Printf("\n")
		fig.Print()
	}
	fmt.Printf("\n\n")
}
