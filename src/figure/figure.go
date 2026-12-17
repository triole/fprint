package figure

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
)

var (
	fontCacheMu sync.Mutex
	fontCache   = make(map[string]font)
)

const asciiOffset = 32
const firstASCII = ' '
const lastASCII = '~'

type figure struct {
	phrase string
	font
	strict bool
	color  string
}

func NewFigure(phrase, fontName string, strict bool) (figure, error) {
	if strict {
		for _, char := range phrase {
			if char < firstASCII || char > lastASCII {
				return figure{}, fmt.Errorf("invalid input character %q", char)
			}
		}
	}
	font, err := newFont(fontName)
	if err != nil {
		return figure{}, err
	}
	if font.reverse {
		phrase = reverse(phrase)
	}
	return figure{phrase: phrase, font: font, strict: strict}, nil
}

func NewColorFigure(phrase, fontName, color string, strict bool) (figure, error) {
	color = strings.ToLower(color)
	if color != "" {
		if _, found := colors[color]; !found {
			s := ""
			keys := make([]string, 0, len(colors))
			for k := range colors {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if k != "reset" {
					s += colors[k] + k + " "
				}
			}
			s += colors["reset"]
			return figure{}, fmt.Errorf("invalid color. must be one of: %s", s)
		}
	}

	fig, err := NewFigure(phrase, fontName, strict)
	if err != nil {
		return figure{}, err
	}
	fig.color = color
	return fig, nil
}

func (fig figure) Slicify() (rows []string, err error) {
	for r := 0; r < fig.font.height; r++ {
		printRow := ""
		for _, char := range fig.phrase {
			if char < firstASCII || char > lastASCII {
				if fig.strict {
					return nil, fmt.Errorf("invalid input character %q", char)
				}
				char = '?'
			}
			fontIndex := char - asciiOffset
			charRowText := scrub(fig.font.letters[fontIndex][r], fig.font.hardblank)
			printRow += charRowText
		}
		if r < fig.font.baseline || len(strings.TrimSpace(printRow)) > 0 {
			rows = append(rows, strings.TrimRight(printRow, " "))
		}
	}
	return rows, nil
}

func scrub(text string, char byte) string {
	return strings.Replace(text, string(char), " ", -1)
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func newFont(name string) (f font, err error) {
	f.setName(name)
	fontCacheMu.Lock()
	defer fontCacheMu.Unlock()
	if cached, ok := fontCache[f.name]; ok {
		return cached, nil
	}
	fontPath := "fonts/" + f.name + ".flf"
	if !fs.ValidPath(fontPath) {
		return font{}, fmt.Errorf("invalid font name %q", f.name)
	}
	fontBytes, readErr := fontFS.ReadFile(fontPath)
	if readErr != nil {
		if errors.Is(readErr, fs.ErrNotExist) {
			return font{}, fmt.Errorf("font %q does not exist", f.name)
		}
		return font{}, fmt.Errorf("unable to read font %q: %w", f.name, readErr)
	}
	scanner := bufio.NewScanner(bytes.NewReader(fontBytes))
	if err := f.setAttributes(scanner); err != nil {
		return font{}, fmt.Errorf("font %q: %w", f.name, err)
	}
	if err := f.setLetters(scanner); err != nil {
		return font{}, fmt.Errorf("font %q: %w", f.name, err)
	}
	fontCache[f.name] = f
	return f, nil
}
