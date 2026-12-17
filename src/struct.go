package main

import "gopkg.in/yaml.v3"

type optionalString struct {
	Set   bool
	Value string
}

func (o *optionalString) UnmarshalYAML(node *yaml.Node) error {
	o.Set = true
	if node.Tag == "!!null" {
		o.Value = ""
		return nil
	}
	return node.Decode(&o.Value)
}

type tConfigLine struct {
	Txt optionalString `yaml:"text"`
	Fnt optionalString `yaml:"font"`
	Col optionalString `yaml:"color"`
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
