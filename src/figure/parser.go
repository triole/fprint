package figure

import (
	"fmt"
	"strconv"
	"strings"
)

const signature = "flf2"
const reverseFlag = "1"

var charDelimiters = [3]string{"@", "#", "$"}
var hardblanksBlacklist = [2]byte{'a', '2'}

func getHeight(metadata string) (int, error) {
	data := strings.Fields(metadata)
	if len(data) < 2 {
		return 0, fmt.Errorf("missing height in font header")
	}
	height, err := strconv.Atoi(data[1])
	if err != nil || height <= 0 {
		return 0, fmt.Errorf("invalid font height %q", data[1])
	}
	return height, nil
}

func getBaseline(metadata string) (int, error) {
	data := strings.Fields(metadata)
	if len(data) < 3 {
		return 0, fmt.Errorf("missing baseline in font header")
	}
	baseline, err := strconv.Atoi(data[2])
	if err != nil || baseline < 0 {
		return 0, fmt.Errorf("invalid font baseline %q", data[2])
	}
	return baseline, nil
}

func getHardblank(metadata string) (byte, error) {
	data := strings.Fields(metadata)
	if len(data) == 0 || len(data[0]) == 0 {
		return 0, fmt.Errorf("missing hardblank in font header")
	}
	datum := data[0]
	hardblank := datum[len(datum)-1]
	if hardblank == hardblanksBlacklist[0] || hardblank == hardblanksBlacklist[1] {
		return ' ', nil
	}
	return hardblank, nil
}

func getReverse(metadata string) bool {
	data := strings.Fields(metadata)
	return len(data) > 6 && data[6] == reverseFlag
}

func lastCharLine(text string, height int) bool {
	endOfLine, length := "  ", 2
	if height == 1 && len(text) > 0 {
		length = 1
	}
	if len(text) >= length {
		endOfLine = text[len(text)-length:]
	}
	return endOfLine == strings.Repeat(charDelimiters[0], length) ||
		endOfLine == strings.Repeat(charDelimiters[1], length) ||
		endOfLine == strings.Repeat(charDelimiters[2], length)
}
