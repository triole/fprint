package figure

import (
	"bufio"
	"fmt"
	"strings"
)

const defaultFont = "standard"

var colors = map[string]string{
	"reset":   "\033[0m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"purple":  "\033[35m",
	"cyan":    "\033[36m",
	"lred":    "\033[91m",
	"lgreen":  "\033[92m",
	"lyellow": "\033[93m",
	"lblue":   "\033[94m",
	"lpurple": "\033[95m",
	"lcyan":   "\033[96m",
	"gray":    "\033[37m",
	"white":   "\033[97m",
}

type font struct {
	name      string
	height    int
	baseline  int
	hardblank byte
	reverse   bool
	letters   [][]string
}

func (f *font) setName(name string) {
	f.name = name
	if len(name) < 1 {
		f.name = defaultFont
	}
}

func (f *font) setAttributes(scanner *bufio.Scanner) error {
	found := false
	for scanner.Scan() {
		text := scanner.Text()
		if strings.HasPrefix(text, signature) {
			height, err := getHeight(text)
			if err != nil {
				return err
			}
			baseline, err := getBaseline(text)
			if err != nil {
				return err
			}
			if baseline > height {
				return fmt.Errorf("baseline %d exceeds font height %d", baseline, height)
			}
			hardblank, err := getHardblank(text)
			if err != nil {
				return err
			}
			f.height = height
			f.baseline = baseline
			f.hardblank = hardblank
			f.reverse = getReverse(text)
			found = true
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("missing %s font header", signature)
	}
	return nil
}

func (f *font) setLetters(scanner *bufio.Scanner) error {
	f.letters = append(f.letters, make([]string, f.height, f.height))
	for i := range f.letters[0] {
		f.letters[0][i] = "  "
	}
	letterIndex := 0
	for scanner.Scan() {
		text, cutLength, letterIndexInc := scanner.Text(), 1, 0
		if lastCharLine(text, f.height) {
			f.letters = append(f.letters, []string{})
			letterIndexInc = 1
			if f.height > 1 {
				cutLength = 2
			}
		}
		if letterIndex > 0 {
			appendText := ""
			if len(text) > 1 {
				appendText = text[:len(text)-cutLength]
			}
			f.letters[letterIndex] = append(f.letters[letterIndex], appendText)
		}
		letterIndex += letterIndexInc
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	glyphCount := int(lastASCII-firstASCII) + 1
	if len(f.letters) < glyphCount {
		return fmt.Errorf("expected at least %d glyphs, found %d", glyphCount, len(f.letters))
	}
	for i := 0; i < glyphCount; i++ {
		if len(f.letters[i]) < f.height {
			return fmt.Errorf("glyph %q has %d rows, expected %d", rune(i+asciiOffset), len(f.letters[i]), f.height)
		}
	}
	return nil
}
