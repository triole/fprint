package figure

import (
	"bufio"
	"bytes"
	"log"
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

func NewFigure(phrase, fontName string, strict bool) figure {
	font := newFont(fontName)
	if font.reverse {
		phrase = reverse(phrase)
	}
	return figure{phrase: phrase, font: font, strict: strict}
}

func NewColorFigure(phrase, fontName, color string, strict bool) figure {
	color = strings.ToLower(color)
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
		log.Fatalf("invalid color. must be one of: %s", s)
	}

	fig := NewFigure(phrase, fontName, strict)
	fig.color = color
	return fig
}

func (fig figure) Slicify() (rows []string) {
	for r := 0; r < fig.font.height; r++ {
		printRow := ""
		for _, char := range fig.phrase {
			if char < firstASCII || char > lastASCII {
				if fig.strict {
					log.Fatal("invalid input.")
				} else {
					char = '?'
				}
			}
			fontIndex := char - asciiOffset
			charRowText := scrub(fig.font.letters[fontIndex][r], fig.font.hardblank)
			printRow += charRowText
		}
		if r < fig.font.baseline || len(strings.TrimSpace(printRow)) > 0 {
			rows = append(rows, strings.TrimRight(printRow, " "))
		}
	}
	return rows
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

func newFont(name string) (f font) {
	f.setName(name)
	fontCacheMu.Lock()
	defer fontCacheMu.Unlock()
	if cached, ok := fontCache[f.name]; ok {
		return cached
	}
	fontBytes, err := fontFS.ReadFile("fonts/" + f.name + ".flf")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(fontBytes))
	f.setAttributes(scanner)
	f.setLetters(scanner)
	fontCache[f.name] = f
	return f
}
