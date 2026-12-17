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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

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

func initConfig(fil string, msgArr []string) (conf tConf) {
	if len(msgArr) != 0 {
		for _, el := range msgArr {
			conf.Txt = append(conf.Txt, tLine{
				Txt:         el,
				Fnt:         CLI.Font,
				Col:         firstNonEmpty(CLI.Colour, "white"),
				ColExplicit: CLI.Colour != "",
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
		if el.Txt != nil {
			txt = *el.Txt
		}
		fnt := CLI.Font
		if el.Fnt != nil {
			fnt = *el.Fnt
		}
		col := firstNonEmpty(CLI.Colour, "white")
		colExplicit := CLI.Colour != ""
		if el.Col != nil {
			col = *el.Col
			colExplicit = *el.Col != ""
		}
		conf.Txt = append(conf.Txt, tLine{
			Txt:         txt,
			Fnt:         fnt,
			Col:         col,
			ColExplicit: colExplicit,
		})
	}
	if len(conf.Txt) == 0 {
		conf.Txt = []tLine{{
			Txt:         defaultMsg,
			Fnt:         CLI.Font,
			Col:         firstNonEmpty(CLI.Colour, "white"),
			ColExplicit: CLI.Colour != "",
		}}
	}

	return
}
