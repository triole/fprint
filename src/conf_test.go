package main

import (
	"reflect"
	"testing"
)

func TestReadConfig(t *testing.T) {
	assertConfig(t, "../test/all.yaml",
		[]tLine{{Txt: "hello world", Fnt: "big", Col: "red"}})
	assertConfig(t, "../test/no_font.yaml",
		[]tLine{{Txt: "hello world", Fnt: "", Col: "red"}})
	assertConfig(t, "../test/only_col.yaml",
		[]tLine{{Txt: defaultMsg, Fnt: "", Col: "red"}})
	assertConfig(t, "../test/only_text.yaml",
		[]tLine{{Txt: "hello world", Fnt: "", Col: "white"}})
	assertConfig(t, "../test/empty.yaml",
		[]tLine{{Txt: defaultMsg, Fnt: "", Col: "white"}})
}

func TestReadConfigOrder(t *testing.T) {
	assertConfig(t, "../test/order.yml",
		[]tLine{
			{Txt: "first line", Fnt: "small", Col: "red"},
			{Txt: "second line", Fnt: "big", Col: "blue"},
		})
}

func TestConfigEntryOverridesCLI(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = "small"
	CLI.Colour = "blue"

	assertConfig(t, "../test/all.yaml",
		[]tLine{{Txt: "hello world", Fnt: "big", Col: "red"}})
}

func TestCLIProvidesDefaults(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = "small"
	CLI.Colour = "blue"

	assertConfig(t, "../test/only_text.yaml",
		[]tLine{{Txt: "hello world", Fnt: "small", Col: "blue"}})
}

func TestCLIMessageOverridesConfigLines(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = "small"
	CLI.Colour = "blue"

	msg := initConfig("../test/order.yml", []string{"from cli", "second cli line"})
	want := []tLine{
		{Txt: "from cli", Fnt: "small", Col: "blue"},
		{Txt: "second cli line", Fnt: "small", Col: "blue"},
	}
	if !reflect.DeepEqual(msg.Txt, want) {
		t.Errorf("CLI message override failed: got %#v, want %#v", msg.Txt, want)
	}
}

func TestDecodeConfigRejectsUnknownFields(t *testing.T) {
	_, err := decodeConfig([]byte("- text: \"hello\"\n  colour: \"red\"\n"))
	if err == nil {
		t.Fatal("expected error for unknown config field")
	}
}

func assertConfig(t *testing.T, fil string, wantTxt []tLine) {
	t.Helper()
	msg := initConfig(fil, []string{})
	if !reflect.DeepEqual(msg.Txt, wantTxt) {
		t.Errorf("Line assert failed for %q: got %#v, want %#v", fil, msg.Txt, wantTxt)
	}
}
