package figure

import (
	"fmt"
	"sort"
	"strings"
)

func (fig figure) Print() error {
	rows, err := fig.Slicify()
	if err != nil {
		return err
	}
	for _, printRow := range rows {
		if fig.color != "" {
			printRow = colors[fig.color] + printRow + colors["reset"]
		}
		fmt.Println(printRow)
	}
	return nil
}

func normalizeColor(color string) (string, error) {
	color = strings.ToLower(color)
	if color == "" {
		return "", nil
	}
	if _, ok := colors[color]; !ok {
		keys := make([]string, 0, len(colors))
		for k := range colors {
			if k != "reset" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		return "", fmt.Errorf("invalid color %q. must be one of: %s", color, strings.Join(keys, ", "))
	}
	return color, nil
}

func Colorize(text, color string) (string, error) {
	color, err := normalizeColor(color)
	if err != nil {
		return "", err
	}
	if color == "" {
		return text, nil
	}
	return colors[color] + text + colors["reset"], nil
}

func GetFontList() ([]string, error) {
	entries, err := fontFS.ReadDir("fonts")
	if err != nil {
		return nil, fmt.Errorf("unable to read fonts: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".flf") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".flf"))
	}
	sort.Strings(names)
	return names, nil
}

func PrintFontList() error {
	fonts, err := GetFontList()
	if err != nil {
		return err
	}
	for _, font := range fonts {
		fmt.Println(font)
	}
	return nil
}
