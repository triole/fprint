package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadConfig(t *testing.T) {
	assertConfig(t, "../test/all.yaml",
		[]tLine{{Txt: "hello world", Fnt: "big", Col: "red", ColExplicit: true}})
	assertConfig(t, "../test/no_font.yaml",
		[]tLine{{Txt: "hello world", Fnt: "", Col: "red", ColExplicit: true}})
	assertConfig(t, "../test/only_col.yaml",
		[]tLine{{Txt: defaultMsg, Fnt: "", Col: "red", ColExplicit: true}})
	assertConfig(t, "../test/only_text.yaml",
		[]tLine{{Txt: "hello world", Fnt: "", Col: "white"}})
	assertConfig(t, "../test/omitted.yaml",
		[]tLine{{Txt: defaultMsg, Fnt: "", Col: "white"}})
	assertConfig(t, "../test/empty_line.yaml",
		[]tLine{
			{Txt: "first line", Fnt: "", Col: "red", ColExplicit: true},
			{Txt: "", Fnt: "", Col: "white"},
			{Txt: "third line", Fnt: "", Col: "blue", ColExplicit: true},
		})
}

func TestReadConfigOrder(t *testing.T) {
	assertConfig(t, "../test/order.yml",
		[]tLine{
			{Txt: "first line", Fnt: "small", Col: "red", ColExplicit: true},
			{Txt: "second line", Fnt: "big", Col: "blue", ColExplicit: true},
		})
}

func TestConfigEntryOverridesCLI(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("small")
	CLI.Colour = strPtr("blue")

	assertConfig(t, "../test/all.yaml",
		[]tLine{{Txt: "hello world", Fnt: "big", Col: "red", ColExplicit: true}})
}

func TestCLIProvidesDefaults(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("small")
	CLI.Colour = strPtr("blue")

	assertConfig(t, "../test/only_text.yaml",
		[]tLine{{Txt: "hello world", Fnt: "small", Col: "blue", ColExplicit: true}})
}

func TestCLIMessageOverridesConfigLines(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("small")
	CLI.Colour = strPtr("blue")

	msg := initConfig("../test/order.yml", []string{"from cli", "second cli line"})
	want := []tLine{
		{Txt: "from cli", Fnt: "small", Col: "blue", ColExplicit: true},
		{Txt: "second cli line", Fnt: "small", Col: "blue", ColExplicit: true},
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

func TestDecodeConfigReadsMultipleDocuments(t *testing.T) {
	lines, err := decodeConfig([]byte("- text: \"one\"\n---\n- text: \"two\"\n  color: \"red\"\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []tConfigLine{
		{Txt: optionalString{Set: true, Value: "one"}},
		{Txt: optionalString{Set: true, Value: "two"}, Col: optionalString{Set: true, Value: "red"}},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("got %#v, want %#v", lines, want)
	}
}

func TestDecodeConfigDistinguishesOmittedAndEmptyText(t *testing.T) {
	lines, err := decodeConfig([]byte("- font: \"big\"\n- text: \"\"\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []tConfigLine{
		{Fnt: optionalString{Set: true, Value: "big"}},
		{Txt: optionalString{Set: true, Value: ""}},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("got %#v, want %#v", lines, want)
	}
}

func TestCLIMessageSkipsMissingConfig(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("small")
	CLI.Colour = strPtr("blue")

	msg := initConfig("../test/does-not-exist.yaml", []string{"from cli"})
	want := []tLine{{Txt: "from cli", Fnt: "small", Col: "blue", ColExplicit: true}}
	if !reflect.DeepEqual(msg.Txt, want) {
		t.Errorf("got %#v, want %#v", msg.Txt, want)
	}
}

func TestConfigExplicitEmptyValues(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("small")
	CLI.Colour = strPtr("blue")

	fil := filepath.Join(t.TempDir(), "config.yaml")
	content := "- text: \"\"\n  font: \"\"\n  color: \"\"\n"
	if err := os.WriteFile(fil, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	msg := initConfig(fil, []string{})
	want := []tLine{{Txt: "", Fnt: "", Col: "", ColExplicit: false}}
	if !reflect.DeepEqual(msg.Txt, want) {
		t.Errorf("got %#v, want %#v", msg.Txt, want)
	}
}

func TestCLIExplicitEmptyValues(t *testing.T) {
	old := CLI
	t.Cleanup(func() { CLI = old })
	CLI.Font = strPtr("")
	CLI.Colour = strPtr("")

	assertConfig(t, "../test/only_text.yaml",
		[]tLine{{Txt: "hello world", Fnt: "", Col: "", ColExplicit: false}})

	msg := initConfig("../test/all.yaml", []string{"from cli"})
	want := []tLine{{Txt: "from cli", Fnt: "", Col: "", ColExplicit: false}}
	if !reflect.DeepEqual(msg.Txt, want) {
		t.Errorf("got %#v, want %#v", msg.Txt, want)
	}
}

func strPtr(s string) *string {
	return &s
}

func assertConfig(t *testing.T, fil string, wantTxt []tLine) {
	t.Helper()
	msg := initConfig(fil, []string{})
	if !reflect.DeepEqual(msg.Txt, wantTxt) {
		t.Errorf("Line assert failed for %q: got %#v, want %#v", fil, msg.Txt, wantTxt)
	}
}
