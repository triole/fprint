package figure

import (
	"fmt"
	"sort"
	"strings"
)

func (fig figure) Print() {
	for _, printRow := range fig.Slicify() {
		if fig.color != "" {
			printRow = colors[fig.color] + printRow + colors["reset"]
		}
		fmt.Println(printRow)
	}
}

func GetFontList() []string {
	entries, err := fontFS.ReadDir("fonts")
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".flf") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".flf"))
	}
	sort.Strings(names)
	return names
}

func PrintFontList() {
	for _, font := range GetFontList() {
		fmt.Println(font)
	}
}
