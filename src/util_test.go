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
