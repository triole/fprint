package main

type tConfigLine struct {
	Txt *string `yaml:"text"`
	Fnt *string `yaml:"font"`
	Col *string `yaml:"color"`
}

type tLine struct {
	Txt         string
	Fnt         string
	Col         string
	ColExplicit bool
}

type tConf struct {
	Txt []tLine
}
