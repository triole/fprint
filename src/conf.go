package main

import (
	"bytes"
	"errors"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

var (
	defaultMsg = "sphinx of black quartz"
)

func decodeConfig(content []byte) (lines []tConfigLine, err error) {
	dec := yaml.NewDecoder(bytes.NewReader(content))
	dec.KnownFields(true)
	for {
		var doc []tConfigLine
		err = dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return nil, err
		}
		lines = append(lines, doc...)
	}
}

func cliFont() string {
	if CLI.Font == nil {
		return ""
	}
	return *CLI.Font
}

func cliColour() (string, bool) {
	if CLI.Colour == nil {
		return "white", false
	}
	return *CLI.Colour, *CLI.Colour != ""
}

func initConfig(fil string, msgArr []string) (conf tConf) {
	fnt := cliFont()
	col, colExplicit := cliColour()

	if len(msgArr) != 0 {
		for _, el := range msgArr {
			conf.Txt = append(conf.Txt, tLine{
				Txt:         el,
				Fnt:         fnt,
				Col:         col,
				ColExplicit: colExplicit,
			})
		}
		return
	}

	var lines []tConfigLine
	if fil != "" {
		content, err := os.ReadFile(fil)
		checkx(err, "Unable to read file "+fil)
		lines, err = decodeConfig(content)
		checkx(err, "Unable to decode "+fil)
	}

	for _, el := range lines {
		txt := defaultMsg
		if el.Txt.Set {
			txt = el.Txt.Value
		}
		lineFnt := fnt
		if el.Fnt.Set {
			lineFnt = el.Fnt.Value
		}
		lineCol := col
		lineColExplicit := colExplicit
		if el.Col.Set {
			lineCol = el.Col.Value
			lineColExplicit = el.Col.Value != ""
		}
		conf.Txt = append(conf.Txt, tLine{
			Txt:         txt,
			Fnt:         lineFnt,
			Col:         lineCol,
			ColExplicit: lineColExplicit,
		})
	}
	if len(conf.Txt) == 0 {
		conf.Txt = []tLine{{
			Txt:         defaultMsg,
			Fnt:         fnt,
			Col:         col,
			ColExplicit: colExplicit,
		}}
	}

	return
}
