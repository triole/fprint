package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadLinesPreservesEmptyLines(t *testing.T) {
	lines, err := readLines(strings.NewReader("first\n\nsecond\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"first", "", "second"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("got %#v, want %#v", lines, want)
	}
}

func TestReadLinesHandlesLongLines(t *testing.T) {
	long := strings.Repeat("x", 128*1024)
	lines, err := readLines(strings.NewReader(long + "\nshort"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{long, "short"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("unexpected lines: got %d lines, first length %d", len(lines), len(lines[0]))
	}
}

func TestReadLinesHandlesCRLF(t *testing.T) {
	lines, err := readLines(strings.NewReader("first\r\n\r\nsecond\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"first", "", "second"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("got %#v, want %#v", lines, want)
	}
}

func TestReadLinesEmptyInput(t *testing.T) {
	lines, err := readLines(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 0 {
		t.Fatalf("expected no lines, got %#v", lines)
	}
}

func TestResolveMessage(t *testing.T) {
	tests := []struct {
		name      string
		cliArgs   []string
		stdin     []string
		stdinPipe bool
		want      []string
	}{
		{name: "no input", want: nil},
		{name: "empty piped stdin", stdinPipe: true, want: nil},
		{name: "non-piped stdin ignored", stdin: []string{"ignored"}, want: nil},
		{name: "piped stdin", stdin: []string{"a", "b"}, stdinPipe: true, want: []string{"a", "b"}},
		{name: "cli args joined", cliArgs: []string{"hello", "world"}, want: []string{"hello world"}},
		{name: "cli empty arg", cliArgs: []string{""}, want: []string{""}},
		{name: "cli args override stdin", cliArgs: []string{"cli"}, stdin: []string{"stdin"}, stdinPipe: true, want: []string{"cli"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveMessage(tt.cliArgs, tt.stdin, tt.stdinPipe)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
