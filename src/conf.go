package main

import (
	"bytes"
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
	err = dec.Decode(&lines)
	if err == io.EOF {
		return nil, nil
	}
	return lines, err
}

func initConfig(fil string, msgArr []string) (conf tConf) {
	var lines []tConfigLine

	if fil != "" {
		content, err := os.ReadFile(fil)
		checkx(err, "Unable to read file "+fil)
		lines, err = decodeConfig(content)
		checkx(err, "Unable to decode "+fil)
	}

	if len(msgArr) != 0 {
		for _, el := range msgArr {
			conf.Txt = append(conf.Txt, tLine{
				Txt: el,
				Fnt: CLI.Font,
				Col: firstNonEmpty(CLI.Colour, "white"),
			})
		}
		return
	}

	for _, el := range lines {
		conf.Txt = append(conf.Txt, tLine{
			Txt: firstNonEmpty(el.Txt, defaultMsg),
			Fnt: firstNonEmpty(el.Fnt, CLI.Font),
			Col: firstNonEmpty(el.Col, CLI.Colour, "white"),
		})
	}
	if len(conf.Txt) == 0 {
		conf.Txt = []tLine{{
			Txt: defaultMsg,
			Fnt: CLI.Font,
			Col: firstNonEmpty(CLI.Colour, "white"),
		}}
	}

	return
}
