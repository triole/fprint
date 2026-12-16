package main

import (
	"fmt"

	figure "github.com/triole/go-figure"
)

func printMessage(msg tConf) {
	for _, el := range msg.Txt {
		fmt.Printf("\n")
		if el.Fnt == "" {
			fmt.Printf("%s\n", el.Txt)
			continue
		}
		fig := figure.NewColorFigure(el.Txt, el.Fnt, el.Col, true)
		fig.Print()
	}
	fmt.Printf("\n\n")
}

