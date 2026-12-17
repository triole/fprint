package figure

import (
	"bufio"
	"strings"
	"testing"
)

func TestNewFontIsCached(t *testing.T) {
	first, err := newFont("big")
	if err != nil {
		t.Fatal(err)
	}
	second, err := newFont("big")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.letters) == 0 || len(second.letters) == 0 {
		t.Fatal("expected parsed font letters")
	}
	if &first.letters[0][0] != &second.letters[0][0] {
		t.Fatal("expected newFont to return the cached font")
	}
}

func TestNewFontMissingReturnsError(t *testing.T) {
	_, err := newFont("doesnotexist")
	if err == nil {
		t.Fatal("expected error for missing font")
	}
	if err.Error() != `font "doesnotexist" does not exist` {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewFontInvalidPathReturnsReadError(t *testing.T) {
	_, err := newFont("../standard")
	if err == nil {
		t.Fatal("expected error for invalid font path")
	}
	if err.Error() == `font "../standard" does not exist` {
		t.Fatalf("expected wrapped read error, got: %v", err)
	}
}

func TestAllBundledFontsParse(t *testing.T) {
	names, err := GetFontList()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("expected bundled fonts")
	}
	for _, name := range names {
		if _, err := newFont(name); err != nil {
			t.Errorf("font %q: %v", name, err)
		}
	}
}

func TestMalformedFontHeadersReturnErrors(t *testing.T) {
	headers := []string{
		"not a font header",
		"flf2a$",
		"flf2a$ nope 5",
		"flf2a$ 6 nope",
		"flf2a$ 0 0",
		"flf2a$ 2 3",
	}
	for _, header := range headers {
		var f font
		scanner := bufio.NewScanner(strings.NewReader(header + "\n"))
		if err := f.setAttributes(scanner); err == nil {
			t.Errorf("expected error for header %q", header)
		}
	}
}

func TestTruncatedFontReturnsError(t *testing.T) {
	var f font
	scanner := bufio.NewScanner(strings.NewReader("flf2a$ 2 1\n $@\n $@@\n"))
	if err := f.setAttributes(scanner); err != nil {
		t.Fatalf("unexpected header error: %v", err)
	}
	if err := f.setLetters(scanner); err == nil {
		t.Fatal("expected error for truncated font")
	}
}

func TestNewColorFigureInvalidColorReturnsError(t *testing.T) {
	if _, err := NewColorFigure("hi", "big", "nosuchcolor", true); err == nil {
		t.Fatal("expected error for invalid color")
	}
}

func TestStrictNonASCIIReturnsError(t *testing.T) {
	if _, err := NewColorFigure("grüße", "big", "", true); err == nil {
		t.Fatal("expected error for non-ASCII input")
	}
}
